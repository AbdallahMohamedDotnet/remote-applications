package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// sign mints a ticket the way the host backend's signTicket does.
func sign(token string, expires time.Time, nonce, viewerID string) string {
	claims := strconv.FormatInt(expires.UnixMilli(), 10) + "." + nonce + "." + viewerID
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("ws:" + claims))
	return claims + "." + hex.EncodeToString(mac.Sum(nil))
}

func TestTicketsAreRedeemedOnceBeforeTheyExpire(t *testing.T) {
	now := time.Now()
	token := []byte("install-token")
	viewer := strings.Repeat("ab", 32)
	nonce := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	book := ticketBook{used: map[string]int64{}}

	ticket := sign(string(token), now.Add(time.Minute), nonce, viewer)
	if got := book.redeem(token, ticket, now); got != viewer {
		t.Fatalf("a valid ticket was refused: %q", got)
	}
	if got := book.redeem(token, ticket, now); got != "" {
		t.Fatal("a ticket was redeemed twice")
	}
	for name, ticket := range map[string]string{
		"expired":       sign(string(token), now.Add(-time.Second), nonce, viewer),
		"too far ahead": sign(string(token), now.Add(3*time.Minute), nonce, viewer),
		"other token":   sign("another-token", now.Add(time.Minute), nonce, viewer),
		"bad nonce":     sign(string(token), now.Add(time.Minute), "abc", viewer),
		"bad viewer":    sign(string(token), now.Add(time.Minute), nonce, "viewer"),
		"truncated":     "1.2.3",
	} {
		if got := book.redeem(token, ticket, now); got != "" {
			t.Errorf("%s ticket was accepted", name)
		}
	}
	if got := book.redeem(nil, sign("", now.Add(time.Minute), "BCDEFGHIJKLMNOPQRSTUVWXYZA", viewer), now); got != "" {
		t.Fatal("an install without a token accepted a ticket")
	}
}

func TestOnlyLoopbackCallersSkipTheToken(t *testing.T) {
	s := New(Config{Token: []byte("secret")}, nil)
	for address, want := range map[string]bool{"127.0.0.1:5000": true, "[::1]:5000": true, "10.0.0.2:5000": false, "127.0.0.2:5000": false} {
		request := httptest.NewRequest("GET", "/api/ports", nil)
		request.RemoteAddr = address
		if got := s.authorizedHTTP(request); got != want {
			t.Errorf("%s: authorized %v", address, got)
		}
	}
	request := httptest.NewRequest("GET", "/api/ports", nil)
	request.RemoteAddr = "10.0.0.2:5000"
	request.Header.Set("X-Browser-Token", "secret")
	if !s.authorizedHTTP(request) {
		t.Fatal("the token was refused")
	}
}

func TestUpgradesNeedATicketOrLoopback(t *testing.T) {
	s := New(Config{Token: []byte("secret")}, nil)
	for _, tc := range []struct{ path, address string }{
		{"/ws", "10.0.0.2:5000"},
		{"/ws?ticket=forged", "10.0.0.2:5000"},
		{"/ws/desktop", "127.0.0.1:5000"},
		{"/elsewhere", "127.0.0.1:5000"},
	} {
		request := httptest.NewRequest("GET", tc.path, nil)
		request.RemoteAddr = tc.address
		request.Header.Set("Upgrade", "websocket")
		request.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
		response := httptest.NewRecorder()
		s.ServeHTTP(response, request)
		if response.Code != 401 {
			t.Errorf("%s from %s answered %d", tc.path, tc.address, response.Code)
		}
	}
}

func TestParseListenersSkipsChromiumTheEditorAndDuplicates(t *testing.T) {
	output := `LISTEN 0 511 0.0.0.0:3000 0.0.0.0:* users:(("node",pid=1,fd=20))
LISTEN 0 511 [::]:3000 [::]:* users:(("node",pid=1,fd=21))
LISTEN 0 10 127.0.0.1:9222 0.0.0.0:* users:(("chrome",pid=2,fd=72))
LISTEN 0 128 *:8842 *:* users:(("code-server",pid=3,fd=9))
LISTEN 0 128 127.0.0.1:5432 0.0.0.0:*

short line`
	got, _ := json.Marshal(parseListeners(output, 9222))
	if string(got) != `[{"port":3000,"name":"node"},{"port":5432,"name":"unknown"}]` {
		t.Fatalf("got %s", got)
	}
}

func TestHTTPURLAcceptsOnlyWebAddresses(t *testing.T) {
	for value, want := range map[string]string{
		"https://Example.TEST":        "https://example.test/",
		"http://localhost:3000/a?b=c": "http://localhost:3000/a?b=c",
		"HTTPS://example.test/path":   "https://example.test/path",
	} {
		if got, err := httpURL(value); err != nil || got != want {
			t.Errorf("%s: %q %v", value, got, err)
		}
	}
	for value, want := range map[string]string{
		"javascript:alert(1)": "Enter an HTTP or HTTPS address.",
		"file:///etc/passwd":  "Enter an HTTP or HTTPS address.",
		"example.test":        "Invalid URL",
		"http://":             "Invalid URL",
	} {
		if _, err := httpURL(value); err == nil || err.Error() != want {
			t.Errorf("%s: %v", value, err)
		}
	}
}

func TestParseActionReadsLooseValues(t *testing.T) {
	request := parseAction(json.RawMessage(`{"action":"find","id":"ab","value":42}`))
	if request.Action != "find" || request.ID != "ab" || request.Value == nil || *request.Value != "42" {
		t.Fatalf("%+v", request)
	}
	if request := parseAction(json.RawMessage(`{"action":"new","value":null}`)); request.Value != nil {
		t.Fatal("a null value must open a blank tab")
	}
	if request := parseAction(nil); request.Action != "" {
		t.Fatalf("%+v", request)
	}
}

func TestLeadingID(t *testing.T) {
	for data, want := range map[string]int64{`{"id":1000000001,"result":{}}`: 1000000001, `{"id":7,"result":{}}`: 7} {
		if got, ok := leadingID([]byte(data)); !ok || got != want {
			t.Errorf("%s: %d %v", data, got, ok)
		}
	}
	if _, ok := leadingID([]byte(`{"method":"Page.frameNavigated"}`)); ok {
		t.Fatal("an event has no id")
	}
}
