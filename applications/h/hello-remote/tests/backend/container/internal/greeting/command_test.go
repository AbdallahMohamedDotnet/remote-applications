package greeting

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCommandReportsBuildVersion(t *testing.T) {
	var output bytes.Buffer
	if err := Run([]string{"--version"}, "1.2.3", nil, &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "1.2.3\n" {
		t.Fatalf("unexpected version output %q", got)
	}
}

func TestCommandRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		nil, {"unknown"}, {"serve"}, {"serve", "--port", "-1"},
		{"health", "--port", "65536"}, {"health", "--port", "invalid"},
	} {
		if err := Run(args, "dev", nil, io.Discard); err == nil {
			t.Errorf("accepted invalid arguments %q", args)
		}
	}
}

func TestHealthCommandProbesConfiguredPort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port
	if err := Run([]string{"health", "--port", strconv.Itoa(port)}, "dev", nil, io.Discard); err != nil {
		t.Fatal(err)
	}
}

func TestServeRejectsMissingOrMalformedGreetingBeforeListening(t *testing.T) {
	for _, value := range []string{"", "!", "\n"} {
		err := Run([]string{"serve", "--port", "8080"}, "dev", func(string) string { return value }, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "HELLO_GREETING_B64") {
			t.Errorf("greeting %q: %v", value, err)
		}
	}
}
