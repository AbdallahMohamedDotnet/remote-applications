// Package devtools talks to Chromium's DevTools protocol on loopback: the
// HTTP endpoints that list and close pages, one-shot commands, and long-lived
// sessions on a page.
package devtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const (
	// requestTimeout bounds one call to Chromium's HTTP endpoints.
	requestTimeout = 3500 * time.Millisecond
	// commandTimeout bounds a one-shot command, connection included.
	commandTimeout = 8 * time.Second
	// maxMessageBytes bounds what Chromium may send in one message; a
	// full-page screenshot is the largest.
	maxMessageBytes = 256 << 20
)

// ErrOffline means Chromium's DevTools endpoint did not answer at all.
var ErrOffline = errors.New("Chromium is offline. Choose Try again to start it.")

// Endpoint is Chromium's DevTools server on 127.0.0.1.
type Endpoint struct {
	Port   int
	client *http.Client
}

// NewEndpoint returns the endpoint on the given loopback port.
func NewEndpoint(port int) *Endpoint {
	return &Endpoint{Port: port, client: &http.Client{Timeout: requestTimeout}}
}

func (e *Endpoint) baseURL() string {
	return "http://127.0.0.1:" + strconv.Itoa(e.Port)
}

// PageSocketURL is the DevTools socket of one page.
func (e *Endpoint) PageSocketURL(id string) string {
	return "ws://127.0.0.1:" + strconv.Itoa(e.Port) + "/devtools/page/" + id
}

func (e *Endpoint) get(ctx context.Context, path string, into any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, e.baseURL()+path, nil)
	if err != nil {
		return err
	}
	response, err := e.client.Do(request)
	if err != nil {
		return ErrOffline
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return errors.New("Chromium rejected the request.")
	}
	if into == nil {
		return nil
	}
	return json.NewDecoder(response.Body).Decode(into)
}

// Ready reports whether Chromium answers on its DevTools port.
func (e *Endpoint) Ready(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var version struct{}
	return e.get(ctx, "/json/version", &version) == nil
}

// BrowserSocketURL is the browser-level DevTools socket.
func (e *Endpoint) BrowserSocketURL(ctx context.Context) (string, error) {
	var version struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := e.get(ctx, "/json/version", &version); err != nil {
		return "", err
	}
	if version.WebSocketDebuggerURL == "" {
		return "", errors.New("Chromium did not report its DevTools socket.")
	}
	return version.WebSocketDebuggerURL, nil
}

// Page is one entry of Chromium's target list.
type Page struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	FaviconURL string `json:"faviconUrl"`
}

// Pages lists Chromium's targets, pages first in Chromium's own order.
func (e *Endpoint) Pages(ctx context.Context) ([]Page, error) {
	var pages []Page
	if err := e.get(ctx, "/json/list", &pages); err != nil {
		return nil, err
	}
	return pages, nil
}

// ClosePage closes a page.
func (e *Endpoint) ClosePage(ctx context.Context, id string) error {
	return e.get(ctx, "/json/close/"+id, nil)
}

// ActivatePage brings a page to the front of Chromium's window.
func (e *Endpoint) ActivatePage(ctx context.Context, id string) error {
	return e.get(ctx, "/json/activate/"+id, nil)
}

// Command opens socketURL, sends one command and closes the socket again.
func Command(ctx context.Context, socketURL, method string, params any) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	failed := func() error {
		if ctx.Err() != nil {
			return errors.New("Chromium command timed out.")
		}
		return errors.New("Chromium tab disconnected.")
	}
	conn, err := websocket.Dial(ctx, socketURL, maxMessageBytes)
	if err != nil {
		return nil, failed()
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	request, err := encodeCommand(1, method, params)
	if err != nil {
		return nil, err
	}
	if err := conn.WriteMessage(websocket.Text, request); err != nil {
		return nil, failed()
	}
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return nil, failed()
		}
		var reply response
		if json.Unmarshal(data, &reply) != nil || reply.ID == nil || *reply.ID != 1 {
			continue
		}
		return reply.result()
	}
}

// Session is a long-lived DevTools connection that answers each call in turn.
type Session struct {
	conn    *websocket.Conn
	mu      sync.Mutex
	next    int64
	waiting map[int64]chan response
	err     error
}

// Dial opens a session on a DevTools socket.
func Dial(ctx context.Context, socketURL string) (*Session, error) {
	conn, err := websocket.Dial(ctx, socketURL, maxMessageBytes)
	if err != nil {
		return nil, err
	}
	session := &Session{conn: conn, waiting: map[int64]chan response{}}
	go session.read()
	return session, nil
}

func (s *Session) read() {
	for {
		_, data, err := s.conn.ReadMessage()
		if err != nil {
			s.mu.Lock()
			s.err = errors.New("Chromium tab disconnected.")
			for id, waiter := range s.waiting {
				close(waiter)
				delete(s.waiting, id)
			}
			s.mu.Unlock()
			return
		}
		var reply response
		if json.Unmarshal(data, &reply) != nil || reply.ID == nil {
			continue
		}
		s.mu.Lock()
		waiter := s.waiting[*reply.ID]
		delete(s.waiting, *reply.ID)
		s.mu.Unlock()
		if waiter != nil {
			waiter <- reply
		}
	}
}

// Call sends one command and decodes its result into result, when given.
func (s *Session) Call(ctx context.Context, method string, params, result any) error {
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return s.err
	}
	s.next++
	id := s.next
	waiter := make(chan response, 1)
	s.waiting[id] = waiter
	s.mu.Unlock()
	request, err := encodeCommand(id, method, params)
	if err == nil {
		err = s.conn.WriteMessage(websocket.Text, request)
	}
	if err != nil {
		s.forget(id)
		return err
	}
	select {
	case reply, ok := <-waiter:
		if !ok {
			return errors.New("Chromium tab disconnected.")
		}
		raw, err := reply.result()
		if err != nil || result == nil {
			return err
		}
		return json.Unmarshal(raw, result)
	case <-ctx.Done():
		s.forget(id)
		return fmt.Errorf("%s timed out", method)
	}
}

func (s *Session) forget(id int64) {
	s.mu.Lock()
	delete(s.waiting, id)
	s.mu.Unlock()
}

// Close closes the session.
func (s *Session) Close() error {
	return s.conn.Close()
}

type response struct {
	ID     *int64          `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (r response) result() (json.RawMessage, error) {
	if r.Error != nil {
		return nil, errors.New(r.Error.Message)
	}
	if len(r.Result) == 0 {
		return json.RawMessage(`{}`), nil
	}
	return r.Result, nil
}

func encodeCommand(id int64, method string, params any) ([]byte, error) {
	if params == nil {
		params = struct{}{}
	}
	return json.Marshal(struct {
		ID     int64  `json:"id"`
		Method string `json:"method"`
		Params any    `json:"params"`
	}{id, method, params})
}
