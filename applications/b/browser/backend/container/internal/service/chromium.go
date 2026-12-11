package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/devtools"
	"futrx.local/catalog/applications/browser/backend/container/internal/screenshot"
	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const (
	// sessionLinger keeps the shared session after its last viewer leaves, so
	// a reconnecting drawer finds it ready.
	sessionLinger = 2 * time.Minute
	sessionSetup  = 30 * time.Second
	// findLimit bounds the text a find-in-page request searches for.
	findLimit = 300
)

var (
	tabIDPattern      = regexp.MustCompile(`(?i)^[a-f0-9]{32}$`)
	errGoneTab        = errors.New("This tab is no longer available.")
	errStartFirst     = errors.New("Start the browser before accessing its tabs.")
	errUnknownRequest = errors.New("Unknown request.")
)

// session is the shared browser context: Chromium's on-disk default
// profile, so site storage survives viewer disconnects and Chromium restarts.
// Its fields are guarded by Service.mu, except err, which is written once
// before ready closes.
type session struct {
	viewers int
	ready   chan struct{}
	err     error
	context string
	// socket stays open while Chromium runs; its closing clears the session.
	socket *websocket.Conn
	timer  *time.Timer
}

// Tab is one page in the shared context.
type Tab struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	OpenerID string `json:"openerId,omitempty"`
	Favicon  string `json:"favicon"`
}

// browserSessionLocked returns the shared session, starting one when there
// is none. s.mu must be held.
func (s *Service) browserSessionLocked() *session {
	if s.shared != nil {
		return s.shared
	}
	sess := &session{ready: make(chan struct{})}
	s.shared = sess
	go s.setUpSession(sess)
	return sess
}

func (s *Service) setUpSession(sess *session) {
	ctx, cancel := context.WithTimeout(context.Background(), sessionSetup)
	defer cancel()
	err := s.connectSession(ctx, sess)
	if err != nil {
		s.mu.Lock()
		socket := sess.socket
		sess.context = ""
		s.mu.Unlock()
		if socket != nil {
			socket.Close()
		}
		s.clearSession(sess)
		sess.err = err
	}
	close(sess.ready)
}

func (s *Service) connectSession(ctx context.Context, sess *session) error {
	socketURL, err := s.chrome.BrowserSocketURL(ctx)
	if err != nil {
		return err
	}
	socket, err := websocket.Dial(ctx, socketURL, maxChromiumMessageBytes)
	if err != nil {
		return devtools.ErrOffline
	}
	s.mu.Lock()
	sess.socket = socket
	s.mu.Unlock()
	go func() {
		for {
			if _, _, err := socket.ReadMessage(); err != nil {
				s.clearSession(sess)
				return
			}
		}
	}()
	raw, err := s.browserCommand(ctx, "Target.getBrowserContexts", nil)
	if err != nil {
		return err
	}
	var contexts struct {
		Default string `json:"defaultBrowserContextId"`
	}
	if json.Unmarshal(raw, &contexts) != nil || contexts.Default == "" {
		return errors.New("Chromium did not report its default browser context.")
	}
	s.mu.Lock()
	sess.context = contexts.Default
	s.mu.Unlock()
	tabs, err := s.tabs(ctx, contexts.Default)
	if err != nil {
		return err
	}
	if len(tabs) == 0 {
		_, err = s.newTab(ctx, contexts.Default, nil)
	}
	return err
}

// clearSession forgets the shared session once Chromium is gone, and tells
// its viewers the tab list is down.
func (s *Service) clearSession(sess *session) {
	s.mu.Lock()
	if s.shared != sess {
		s.mu.Unlock()
		return
	}
	s.shared = nil
	var targets []*viewer
	for v := range s.viewers {
		if v.session == sess {
			targets = append(targets, v)
		}
	}
	s.mu.Unlock()
	for _, v := range targets {
		v.send(tabsMessage{T: "tabs", Tabs: []Tab{}, Down: true})
	}
}

// releaseSessionLocked drops one viewer's hold on sess. s.mu must be held.
func (s *Service) releaseSessionLocked(sess *session) {
	sess.viewers--
	if sess.viewers > 0 {
		return
	}
	sess.timer = time.AfterFunc(sessionLinger, func() {
		s.mu.Lock()
		if s.shared == sess {
			s.shared = nil
		}
		socket := sess.socket
		s.mu.Unlock()
		if socket != nil {
			socket.Close()
		}
	})
}

// sharedContext is the shared context the CLI works in, once a drawer has
// started it.
func (s *Service) sharedContext(ctx context.Context) (string, error) {
	s.mu.Lock()
	sess := s.shared
	s.mu.Unlock()
	if sess == nil {
		return "", errors.New("Open the Browser drawer before using the Browser CLI.")
	}
	select {
	case <-sess.ready:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if sess.err != nil {
		return "", sess.err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess.context == "" {
		return "", errors.New("Open the Browser drawer before using the Browser CLI.")
	}
	return sess.context, nil
}

func (s *Service) browserCommand(ctx context.Context, method string, params any) (json.RawMessage, error) {
	socketURL, err := s.chrome.BrowserSocketURL(ctx)
	if err != nil {
		return nil, err
	}
	return devtools.Command(ctx, socketURL, method, params)
}

func (s *Service) pageCommand(ctx context.Context, id, method string, params any) (json.RawMessage, error) {
	return devtools.Command(ctx, s.chrome.PageSocketURL(id), method, params)
}

// tabs lists the pages of one browser context, in Chromium's order.
func (s *Service) tabs(ctx context.Context, contextID string) ([]Tab, error) {
	pages, err := s.chrome.Pages(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := s.browserCommand(ctx, "Target.getTargets", nil)
	if err != nil {
		return nil, err
	}
	var targets struct {
		Infos []struct {
			TargetID         string `json:"targetId"`
			BrowserContextID string `json:"browserContextId"`
			OpenerID         string `json:"openerId"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(raw, &targets); err != nil {
		return nil, err
	}
	openers := map[string]string{}
	for _, target := range targets.Infos {
		if target.BrowserContextID == contextID {
			openers[target.TargetID] = target.OpenerID
		}
	}
	list := []Tab{}
	for _, page := range pages {
		opener, scoped := openers[page.ID]
		if page.Type != "page" || !scoped {
			continue
		}
		favicon := ""
		if strings.HasPrefix(page.FaviconURL, "http:") || strings.HasPrefix(page.FaviconURL, "https:") {
			favicon = page.FaviconURL
		}
		list = append(list, Tab{ID: page.ID, Title: page.Title, URL: page.URL, OpenerID: opener, Favicon: favicon})
	}
	return list, nil
}

// agentTabs lists the shared tabs for the CLI, the viewer's selected tab
// first, so a chat turn defaults to the page its sender is looking at.
func (s *Service) agentTabs(ctx context.Context, contextID, viewerID string) ([]Tab, error) {
	list, err := s.tabs(ctx, contextID)
	if err != nil {
		return nil, err
	}
	selected := ""
	if viewerID != "" {
		s.mu.Lock()
		for v := range s.viewers {
			if v.id == viewerID && v.session == s.shared && v.tab != "" {
				selected = v.tab
				break
			}
		}
		s.mu.Unlock()
	}
	for index, tab := range list {
		if index > 0 && tab.ID == selected {
			copy(list[1:index+1], list[:index])
			list[0] = tab
			break
		}
	}
	return list, nil
}

// newTab opens a tab, blank when value is nil.
func (s *Service) newTab(ctx context.Context, contextID string, value *string) (string, error) {
	address := "about:blank"
	if value != nil {
		var err error
		if address, err = httpURL(*value); err != nil {
			return "", err
		}
	}
	raw, err := s.browserCommand(ctx, "Target.createTarget", map[string]string{
		"url": address, "browserContextId": contextID,
	})
	if err != nil {
		return "", err
	}
	var created struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		return "", err
	}
	return created.TargetID, nil
}

// closeTab closes a tab, leaving a blank one in its place when it is the
// last, even when several viewers close tabs at once.
func (s *Service) closeTab(ctx context.Context, contextID, id string) (any, error) {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	list, err := s.tabs(ctx, contextID)
	if err != nil {
		return nil, err
	}
	if !containsTab(list, id) {
		return nil, errGoneTab
	}
	if len(list) == 1 {
		if _, err := s.newTab(ctx, contextID, nil); err != nil {
			return nil, err
		}
	}
	if err := s.chrome.ClosePage(ctx, id); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

func containsTab(list []Tab, id string) bool {
	for _, tab := range list {
		if tab.ID == id {
			return true
		}
	}
	return false
}

// httpURL normalizes an http or https address.
func httpURL(value string) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" {
		return "", errors.New("Invalid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("Enter an HTTP or HTTPS address.")
	}
	if parsed.Host == "" {
		return "", errors.New("Invalid URL")
	}
	parsed.Host = strings.ToLower(parsed.Host)
	if parsed.Path == "" && parsed.RawPath == "" {
		parsed.Path = "/"
	}
	return parsed.String(), nil
}

// actionRequest is one toolbar or CLI action.
type actionRequest struct {
	Action string
	ID     string
	// Value is nil when the request has none.
	Value *string
}

func parseAction(raw json.RawMessage) actionRequest {
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	text := func(name string) (string, bool) {
		value, ok := fields[name]
		if !ok || string(value) == "null" {
			return "", false
		}
		var s string
		if json.Unmarshal(value, &s) == nil {
			return s, true
		}
		return string(value), true
	}
	request := actionRequest{}
	request.Action, _ = text("action")
	request.ID, _ = text("id")
	if value, ok := text("value"); ok {
		request.Value = &value
	}
	return request
}

// action performs one toolbar or CLI action in contextID. Starting needs no
// context.
func (s *Service) action(ctx context.Context, request actionRequest, contextID string) (any, error) {
	switch request.Action {
	case "start":
		if err := s.startBrowser(ctx); err != nil {
			s.logf("start Chromium: %v", err)
			return nil, errors.New("Chromium could not start. See /workspace/.browser/browser.log in the project.")
		}
		return struct{}{}, nil
	case "new":
		id, err := s.newTab(ctx, contextID, request.Value)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, nil
	case "close":
		return s.closeTab(ctx, contextID, request.ID)
	}
	if !tabIDPattern.MatchString(request.ID) {
		return nil, errGoneTab
	}
	list, err := s.tabs(ctx, contextID)
	if err != nil {
		return nil, err
	}
	if !containsTab(list, request.ID) {
		return nil, errGoneTab
	}
	id := request.ID
	switch request.Action {
	case "showDesktopTab":
		if err := s.chrome.ActivatePage(ctx, id); err != nil {
			return nil, err
		}
		return struct{}{}, nil
	case "activate":
		return struct{}{}, nil
	case "navigate":
		value := ""
		if request.Value != nil {
			value = *request.Value
		}
		address, err := httpURL(value)
		if err != nil {
			return nil, err
		}
		raw, err := s.pageCommand(ctx, id, "Page.navigate", map[string]string{"url": address})
		if err != nil {
			return nil, err
		}
		var navigation struct {
			ErrorText string `json:"errorText"`
		}
		if json.Unmarshal(raw, &navigation) == nil && navigation.ErrorText != "" {
			return nil, errors.New(navigation.ErrorText)
		}
		return struct{}{}, nil
	case "reload":
		return s.pageCommand(ctx, id, "Page.reload", nil)
	case "screenshot":
		raw, err := s.pageCommand(ctx, id, "Page.captureScreenshot", map[string]string{"format": "png"})
		if err != nil {
			return nil, err
		}
		var capture struct {
			Data string `json:"data"`
		}
		if err := json.Unmarshal(raw, &capture); err != nil {
			return nil, err
		}
		png, err := base64.StdEncoding.DecodeString(capture.Data)
		if err != nil {
			return nil, err
		}
		if _, err := screenshot.Save(png, ""); err != nil {
			return nil, err
		}
		return map[string]string{"data": capture.Data}, nil
	case "find":
		text := "undefined"
		if request.Value != nil {
			text = *request.Value
		}
		if runes := []rune(text); len(runes) > findLimit {
			text = string(runes[:findLimit])
		}
		quoted, _ := json.Marshal(text)
		return s.pageCommand(ctx, id, "Runtime.evaluate", map[string]any{
			"expression":    "window.find(" + string(quoted) + ", false, false, true)",
			"returnByValue": true,
		})
	case "history":
		return s.pageCommand(ctx, id, "Page.getNavigationHistory", nil)
	case "back", "forward":
		raw, err := s.pageCommand(ctx, id, "Page.getNavigationHistory", nil)
		if err != nil {
			return nil, err
		}
		var history struct {
			CurrentIndex int `json:"currentIndex"`
			Entries      []struct {
				ID int64 `json:"id"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(raw, &history); err != nil {
			return nil, err
		}
		step := 1
		if request.Action == "back" {
			step = -1
		}
		if index := history.CurrentIndex + step; index >= 0 && index < len(history.Entries) {
			if _, err := s.pageCommand(ctx, id, "Page.navigateToHistoryEntry",
				map[string]int64{"entryId": history.Entries[index].ID}); err != nil {
				return nil, err
			}
		}
		return struct{}{}, nil
	}
	return nil, errors.New("Unknown browser action.")
}
