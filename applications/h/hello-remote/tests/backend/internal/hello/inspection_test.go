package hello

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadContainerFacts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
[ "$*" = "exec demo -- /usr/local/bin/hello-remote-info" ] || exit 2
echo "$REPLY"
exit "$STATUS"
`
	if err := os.WriteFile(filepath.Join(dir, "lxc"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STATUS", "0")
	t.Setenv("REPLY", `{"hostname":"demo","cpuCount":4}`)
	facts, err := readContainerFacts("demo")
	if err != nil || facts.Hostname != "demo" || facts.CPUCount != 4 {
		t.Fatalf("facts: %+v, %v", facts, err)
	}
	t.Setenv("REPLY", "offline")
	if _, err := readContainerFacts("demo"); err == nil || !strings.Contains(err.Error(), "decode container response") {
		t.Fatalf("invalid JSON: %v", err)
	}
	t.Setenv("STATUS", "1")
	if _, err := readContainerFacts("demo"); err == nil || !strings.Contains(err.Error(), "offline") {
		t.Fatalf("command failure: %v", err)
	}
}

func TestReadServiceHealth(t *testing.T) {
	for _, tc := range []struct {
		name            string
		status          int
		body, wantError string
	}{
		{"ready", 200, `{"status":"ok","version":"2"}`, ""},
		{"unavailable", 503, "offline", "503"},
		{"malformed", 200, "invalid", "decode health response"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/health" {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			health, err := readServiceHealth(server.Listener.Addr().(*net.TCPAddr).Port)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("wanted %q, got %v", tc.wantError, err)
				}
			} else if err != nil || health.Status != "ok" || health.Version != "2" {
				t.Fatalf("health: %+v, %v", health, err)
			}
		})
	}
}
