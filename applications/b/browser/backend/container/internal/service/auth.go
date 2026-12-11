package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ticketLifetime is the furthest in the future a ticket may expire. The host
// backend mints tickets for 60 seconds; the margin absorbs clock skew.
const ticketLifetime = 120 * time.Second

var (
	noncePattern    = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	viewerIDPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ticketBook redeems tickets, each for one connection before its expiry.
type ticketBook struct {
	mu   sync.Mutex
	used map[string]int64
}

// redeem returns the viewer ID a valid, unused ticket names, or "". A ticket
// is "<expiry ms>.<nonce>.<viewer ID>.<signature>" signed with the token
// (see the host backend's signTicket).
func (b *ticketBook) redeem(token []byte, ticket string, now time.Time) string {
	if len(token) == 0 {
		return ""
	}
	parts := strings.Split(ticket, ".")
	if len(parts) != 4 {
		return ""
	}
	expires, nonce, viewerID, signature := parts[0], parts[1], parts[2], parts[3]
	if !noncePattern.MatchString(nonce) || !viewerIDPattern.MatchString(viewerID) {
		return ""
	}
	expiry, err := strconv.ParseInt(expires, 10, 64)
	nowMs := now.UnixMilli()
	if err != nil || expiry < nowMs || expiry > nowMs+ticketLifetime.Milliseconds() {
		return ""
	}
	mac := hmac.New(sha256.New, token)
	mac.Write([]byte("ws:" + expires + "." + nonce + "." + viewerID))
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(signature), []byte(expected)) != 1 {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for used, until := range b.used {
		if until < nowMs {
			delete(b.used, used)
		}
	}
	if _, seen := b.used[ticket]; seen {
		return ""
	}
	b.used[ticket] = expiry
	return viewerID
}

// isLoopback reports whether the caller is inside the container.
func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	switch host {
	case "127.0.0.1", "::1", "::ffff:127.0.0.1":
		return true
	}
	return false
}

// authorizedHTTP admits loopback callers, and others that present the token.
func (s *Service) authorizedHTTP(r *http.Request) bool {
	if isLoopback(r) {
		return true
	}
	given := []byte(r.Header.Get("X-Browser-Token"))
	return len(s.config.Token) > 0 && subtle.ConstantTimeCompare(given, s.config.Token) == 1
}

func randomUUID() string {
	var id [16]byte
	_, _ = rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:16])
}
