package service

import (
	"context"
	"net"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const foregroundCheckEvery = 1500 * time.Millisecond

// relayDesktop carries QA's headed desktop session (a VNC stream on a Unix
// socket) over a viewer's /ws/desktop connection.
func (s *Service) relayDesktop(conn *websocket.Conn) {
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	err := s.startBrowser(ctx)
	cancel()
	if err != nil {
		return
	}
	peer, err := net.Dial("unix", desktopSocket)
	if err != nil {
		return
	}
	defer peer.Close()
	s.mu.Lock()
	s.desktopViewers++
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.desktopViewers--
		s.mu.Unlock()
	}()
	go func() {
		defer conn.Close()
		buffer := make([]byte, 64<<10)
		for {
			n, err := peer.Read(buffer)
			if n > 0 && conn.WriteMessage(websocket.Binary, buffer[:n]) != nil {
				return
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		opcode, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if opcode == websocket.Binary {
			if _, err := peer.Write(data); err != nil {
				return
			}
		}
	}
}

// watchDesktopForeground republishes the tab list when the desktop's
// foreground tab changes, while anyone watches the desktop.
func (s *Service) watchDesktopForeground(ctx context.Context) {
	ticker := time.NewTicker(foregroundCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		s.mu.Lock()
		skip := s.desktopViewers == 0 || len(s.viewers) == 0 || s.checkingForeground
		if !skip {
			s.checkingForeground = true
		}
		s.mu.Unlock()
		if skip {
			continue
		}
		s.checkForeground(ctx)
	}
}

func (s *Service) checkForeground(ctx context.Context) {
	defer func() {
		s.mu.Lock()
		s.checkingForeground = false
		s.mu.Unlock()
	}()
	// The desktop may be starting or stopping.
	pages, err := s.chrome.Pages(ctx)
	if err != nil {
		return
	}
	first := ""
	for _, page := range pages {
		if page.Type == "page" {
			first = page.ID
			break
		}
	}
	s.mu.Lock()
	changed := first != s.lastDesktopTab
	s.lastDesktopTab = first
	s.mu.Unlock()
	if changed {
		s.schedulePublish()
	}
}
