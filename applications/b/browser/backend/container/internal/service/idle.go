package service

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const idleCheckEvery = time.Minute

// stopWhenIdle stops Chromium once nothing has used it for the idle limit:
// no viewer, no request to this service, and no other client (an agent)
// holding a DevTools connection.
func (s *Service) stopWhenIdle(ctx context.Context) {
	ticker := time.NewTicker(idleCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		connected, err := s.devToolsClients(ctx)
		if err != nil {
			continue
		}
		s.mu.Lock()
		watched := len(s.viewers) > 0 || s.desktopViewers > 0
		s.mu.Unlock()
		if connected || watched {
			s.touch()
		} else if s.idleFor() > s.config.IdleLimit {
			_ = s.launcher.Stop(ctx)
			s.touch()
		}
	}
}

// devToolsClients reports whether any connection to Chromium's DevTools port
// is established.
func (s *Service) devToolsClients(ctx context.Context) (bool, error) {
	filter := "( sport = :" + strconv.Itoa(s.config.CDPPort) + " )"
	output, err := exec.CommandContext(ctx, "ss", "-H", "-tn", "state", "established", filter).Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(output)) != "", nil
}
