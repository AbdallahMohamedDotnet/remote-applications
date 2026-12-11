package service

import (
	"context"
	"encoding/json"
	"regexp"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const (
	publishDelay   = 100 * time.Millisecond
	publishTimeout = 10 * time.Second
)

var targetEventPattern = regexp.MustCompile(`"method":"Target\.target(Created|Destroyed|InfoChanged)"`)

type tabsMessage struct {
	T    string `json:"t"`
	Tabs []Tab  `json:"tabs"`
	Down bool   `json:"down"`
}

// ensureDiscovery subscribes to Chromium's tab events while anyone views.
// One browser-level connection serves every viewer, and the list is pushed
// only when it changes.
func (s *Service) ensureDiscovery() {
	s.mu.Lock()
	if s.discovery != nil || s.discovering || len(s.viewers) == 0 {
		s.mu.Unlock()
		return
	}
	s.discovering = true
	s.mu.Unlock()
	go func() {
		defer func() {
			s.mu.Lock()
			s.discovering = false
			s.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
		defer cancel()
		// Chromium is not running yet when this fails; a start retries.
		socketURL, err := s.chrome.BrowserSocketURL(ctx)
		if err != nil {
			return
		}
		conn, err := websocket.Dial(ctx, socketURL, maxChromiumMessageBytes)
		if err != nil {
			return
		}
		s.mu.Lock()
		if len(s.viewers) == 0 {
			s.mu.Unlock()
			conn.Close()
			return
		}
		s.discovery = conn
		s.mu.Unlock()
		_ = conn.WriteMessage(websocket.Text, []byte(`{"id":1,"method":"Target.setDiscoverTargets","params":{"discover":true}}`))
		go s.watchTargets(conn)
		s.schedulePublish()
	}()
}

func (s *Service) watchTargets(conn *websocket.Conn) {
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		head := data
		if len(head) > 80 {
			head = head[:80]
		}
		if targetEventPattern.Match(head) {
			s.schedulePublish()
		}
	}
	s.mu.Lock()
	current := s.discovery == conn
	if current {
		s.discovery = nil
	}
	s.mu.Unlock()
	if current {
		s.schedulePublish()
	}
}

// schedulePublish coalesces bursts of tab events into one update.
func (s *Service) schedulePublish() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.publishTimer != nil {
		s.publishTimer.Stop()
	}
	s.publishTimer = time.AfterFunc(publishDelay, s.publishTabs)
}

// publishTabs sends the tab list to every viewer of the shared session whose
// last copy differs. A list that cannot be read is sent as down.
func (s *Service) publishTabs() {
	s.mu.Lock()
	s.publishVersion++
	version := s.publishVersion
	sess := s.shared
	contextID := ""
	if sess != nil {
		contextID = sess.context
	}
	s.mu.Unlock()
	if contextID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	list, err := s.tabs(ctx, contextID)
	cancel()
	encoded := "null"
	if err == nil {
		raw, _ := json.Marshal(list)
		encoded = string(raw)
	} else {
		list = []Tab{}
	}
	s.mu.Lock()
	if version != s.publishVersion || sess != s.shared {
		s.mu.Unlock()
		return
	}
	var targets []*viewer
	for v := range s.viewers {
		if v.session != sess || v.lastTabs == encoded {
			continue
		}
		v.lastTabs = encoded
		targets = append(targets, v)
	}
	s.mu.Unlock()
	message := tabsMessage{T: "tabs", Tabs: list, Down: err != nil}
	for _, v := range targets {
		v.send(message)
	}
}
