package service

import (
	"context"
	"net"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Port is a local web server the toolbar offers to open.
type Port struct {
	Port int    `json:"port"`
	Name string `json:"name"`
}

var processPattern = regexp.MustCompile(`\("([^"]+)"`)

func runSS(ctx context.Context) (string, error) {
	output, err := exec.CommandContext(ctx, "ss", "-ltnpH").Output()
	return string(output), err
}

// listPorts finds loopback-reachable listeners that answer HTTP.
func (s *Service) listPorts(ctx context.Context) ([]Port, error) {
	output, err := s.listListeners(ctx)
	if err != nil {
		return nil, err
	}
	candidates := parseListeners(output, s.config.CDPPort)
	found := make([]bool, len(candidates))
	var wait sync.WaitGroup
	for index, candidate := range candidates {
		wait.Add(1)
		go func() {
			defer wait.Done()
			found[index] = speaksHTTP(candidate.Port)
		}()
	}
	wait.Wait()
	ports := []Port{}
	for index, candidate := range candidates {
		if found[index] {
			ports = append(ports, candidate)
		}
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Port < ports[j].Port })
	return ports, nil
}

// parseListeners reads `ss -ltnpH`. Chromium's debugging port and the
// workspace editor are left out.
func parseListeners(output string, cdpPort int) []Port {
	seen := map[int]bool{}
	var listeners []Port
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local := fields[3]
		port, err := strconv.Atoi(local[strings.LastIndex(local, ":")+1:])
		if err != nil || port <= 0 || port == cdpPort || port == editorPort || seen[port] {
			continue
		}
		seen[port] = true
		name := "unknown"
		if len(fields) > 5 {
			if match := processPattern.FindStringSubmatch(fields[5]); match != nil {
				name = match[1]
			}
		}
		listeners = append(listeners, Port{Port: port, Name: name})
	}
	return listeners
}

// speaksHTTP reports whether something on this port answers HTTP. SSH and
// other protocols either stay silent or reply with their own banner.
func speaksHTTP(port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(time.Second))
	if _, err := conn.Write([]byte("HEAD / HTTP/1.0\r\nHost: localhost\r\n\r\n")); err != nil {
		return false
	}
	seen := make([]byte, 0, 5)
	buffer := make([]byte, 5)
	for len(seen) < 5 {
		n, err := conn.Read(buffer[:5-len(seen)])
		seen = append(seen, buffer[:n]...)
		if err != nil {
			break
		}
	}
	return string(seen) == "HTTP/"
}
