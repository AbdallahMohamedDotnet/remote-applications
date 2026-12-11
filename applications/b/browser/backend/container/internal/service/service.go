// Package service is the Browser service. It runs inside the project
// container and drives the shared Chromium. It serves no page: the drawer's
// UI is part of the Remote page and talks to this service over one WebSocket
// that Remote relays (the manifest's `socket` declaration), authenticated by a
// short-lived ticket the host backend mints.
//
// One socket per viewer carries everything, so nothing polls: DevTools
// commands and events for the viewed tab, screencast frames (binary), tab
// list updates pushed as Chromium reports them, and the small requests the
// toolbar makes (open a tab, navigate, list local web servers). Agents in the
// container use the loopback HTTP API through the `browser` command.
package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/chrome"
	"futrx.local/catalog/applications/browser/backend/container/internal/devtools"
	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const (
	// startTimeout bounds one launch of Chromium.
	startTimeout = 60 * time.Second
	// maxViewerMessageBytes bounds one message from a drawer.
	maxViewerMessageBytes = 1 << 20
	// maxChromiumMessageBytes bounds one message from Chromium; screencast
	// frames are the largest.
	maxChromiumMessageBytes = 256 << 20
	// editorPort is the workspace editor's port, kept out of port discovery.
	editorPort = 8842
	// desktopSocket is QA's headed desktop, relayed to /ws/desktop.
	desktopSocket = "/run/remote-browser-qa/desktop.sock"
)

// Config is the service's environment.
type Config struct {
	Port      int
	Bind      string
	CDPPort   int
	IdleLimit time.Duration
	// Token is shared with the host backend, which mints tickets with it.
	// Without one only callers inside the container are accepted.
	Token []byte
	Log   io.Writer
}

// ConfigFromEnv reads the configuration Remote's service unit provides.
func ConfigFromEnv() Config {
	config := Config{
		Port:      chrome.PortFromEnv("BROWSER_PORT", 8856),
		Bind:      os.Getenv("BROWSER_BIND"),
		CDPPort:   chrome.PortFromEnv("BROWSER_CDP_PORT", 9222),
		IdleLimit: 20 * time.Minute,
		Log:       os.Stderr,
	}
	if config.Bind == "" {
		config.Bind = "0.0.0.0"
	}
	if ms, err := strconv.Atoi(os.Getenv("BROWSER_IDLE_MS")); err == nil && ms > 0 {
		config.IdleLimit = time.Duration(ms) * time.Millisecond
	}
	encoded := os.Getenv("BROWSER_ACCESS_TOKEN_B64")
	token, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		token, err = base64.RawStdEncoding.DecodeString(encoded)
	}
	if err != nil {
		fmt.Fprintln(config.Log, "remote-browser: BROWSER_ACCESS_TOKEN_B64 is not base64; only loopback callers are accepted")
		token = nil
	}
	config.Token = token
	return config
}

// Launcher starts and stops Chromium.
type Launcher interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Service is one running Browser service.
type Service struct {
	config   Config
	launcher Launcher
	chrome   *devtools.Endpoint
	tickets  ticketBook
	api      *api
	// activity is when the service was last used, in Unix milliseconds.
	activity atomic.Int64
	// listListeners runs `ss`; replaced in tests.
	listListeners func(ctx context.Context) (string, error)

	startMu  sync.Mutex
	starting *startCall

	// closeMu serializes tab closes, so the last tab is always replaced.
	closeMu sync.Mutex

	// mu guards everything below and every viewer's state.
	mu                 sync.Mutex
	viewers            map[*viewer]struct{}
	shared             *session
	discovery          *websocket.Conn
	discovering        bool
	publishTimer       *time.Timer
	publishVersion     int
	nextViewportOrder  int
	desktopViewers     int
	lastDesktopTab     string
	checkingForeground bool
}

type startCall struct {
	done chan struct{}
	err  error
}

// New returns a service that launches Chromium with launcher.
func New(config Config, launcher Launcher) *Service {
	if config.Log == nil {
		config.Log = io.Discard
	}
	s := &Service{
		config:        config,
		launcher:      launcher,
		chrome:        devtools.NewEndpoint(config.CDPPort),
		tickets:       ticketBook{used: map[string]int64{}},
		viewers:       map[*viewer]struct{}{},
		listListeners: runSS,
	}
	s.touch()
	s.api = &api{
		authorized:    s.authorizedHTTP,
		loopback:      isLoopback,
		ports:         s.listPorts,
		tabs:          s.agentTabs,
		sharedContext: s.sharedContext,
		action:        s.action,
		cursor:        s.publishCursor,
		touch:         s.touch,
	}
	return s
}

func (s *Service) touch() {
	s.activity.Store(time.Now().UnixMilli())
}

func (s *Service) idleFor() time.Duration {
	return time.Since(time.UnixMilli(s.activity.Load()))
}

// ServeHTTP serves the loopback API and the viewers' WebSocket upgrades.
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Upgrade") != "" {
		s.upgrade(w, r)
		return
	}
	s.api.ServeHTTP(w, r)
}

func (s *Service) upgrade(w http.ResponseWriter, r *http.Request) {
	s.touch()
	ticket := r.URL.Query().Get("ticket")
	viewerID := ""
	if ticket != "" {
		viewerID = s.tickets.redeem(s.config.Token, ticket, time.Now())
	} else if isLoopback(r) {
		viewerID = randomUUID()
	}
	desktop := r.URL.Path == "/ws/desktop" && ticket != ""
	if (!desktop && r.URL.Path != "/ws") || r.Header.Get("Sec-WebSocket-Key") == "" || viewerID == "" {
		w.Header().Set("Connection", "close")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	conn, err := websocket.Accept(w, r, maxViewerMessageBytes)
	if err != nil {
		return
	}
	if desktop {
		go s.relayDesktop(conn)
		return
	}
	s.openViewer(conn, viewerID)
}

// Run serves until ctx ends, with the idle shutdown and QA's desktop watch.
func (s *Service) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", net.JoinHostPort(s.config.Bind, strconv.Itoa(s.config.Port)))
	if err != nil {
		return err
	}
	server := &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go s.stopWhenIdle(ctx)
	go s.watchDesktopForeground(ctx)
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// startBrowser launches Chromium once however many callers ask at a time.
func (s *Service) startBrowser(ctx context.Context) error {
	s.startMu.Lock()
	call := s.starting
	if call == nil {
		call = &startCall{done: make(chan struct{})}
		s.starting = call
		go func() {
			launch, cancel := context.WithTimeout(context.Background(), startTimeout)
			call.err = s.launcher.Start(launch)
			cancel()
			s.startMu.Lock()
			s.starting = nil
			s.startMu.Unlock()
			close(call.done)
		}()
	}
	s.startMu.Unlock()
	select {
	case <-call.done:
		return call.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) logf(format string, args ...any) {
	fmt.Fprintf(s.config.Log, "remote-browser: "+format+"\n", args...)
}
