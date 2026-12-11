package devtools

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

// fakeChromium answers DevTools commands the way Chromium does: replies by id,
// with an event before each reply.
func fakeChromium(t *testing.T) (*Endpoint, string) {
	t.Helper()
	var socketURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": socketURL})
	})
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"id":"A","type":"page","title":"One","url":"https://one.test/","faviconUrl":"https://one.test/i.png"}]`))
	})
	mux.HandleFunc("/devtools/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, 1<<20)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var command struct {
				ID     int64           `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			json.Unmarshal(data, &command)
			conn.WriteMessage(websocket.Text, []byte(`{"method":"Page.loadEventFired","params":{}}`))
			if command.Method == "Fail.now" {
				conn.WriteMessage(websocket.Text, []byte(`{"id":`+strconv.FormatInt(command.ID, 10)+`,"error":{"message":"Nope."}}`))
				continue
			}
			reply, _ := json.Marshal(map[string]any{"id": command.ID, "result": map[string]any{"method": command.Method, "params": command.Params}})
			conn.WriteMessage(websocket.Text, reply)
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	port, _ := strconv.Atoi(server.URL[strings.LastIndex(server.URL, ":")+1:])
	socketURL = "ws://127.0.0.1:" + strconv.Itoa(port) + "/devtools/browser/x"
	return NewEndpoint(port), socketURL
}

func TestCommandReturnsTheMatchingReply(t *testing.T) {
	_, socketURL := fakeChromium(t)
	raw, err := Command(context.Background(), socketURL, "Target.getTargets", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"method":"Target.getTargets","params":{}}` {
		t.Fatalf("unexpected result %s", raw)
	}
	if _, err := Command(context.Background(), socketURL, "Fail.now", nil); err == nil || err.Error() != "Nope." {
		t.Fatalf("expected the DevTools error, got %v", err)
	}
}

func TestEndpointListsPagesAndReportsOffline(t *testing.T) {
	endpoint, socketURL := fakeChromium(t)
	ctx := context.Background()
	if got, err := endpoint.BrowserSocketURL(ctx); err != nil || got != socketURL {
		t.Fatalf("socket URL %q %v", got, err)
	}
	pages, err := endpoint.Pages(ctx)
	if err != nil || len(pages) != 1 || pages[0].ID != "A" || pages[0].FaviconURL != "https://one.test/i.png" {
		t.Fatalf("pages %+v %v", pages, err)
	}
	if !endpoint.Ready(ctx) {
		t.Fatal("endpoint should be ready")
	}

	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	offline := NewEndpoint(port)
	if _, err := offline.Pages(ctx); !errors.Is(err, ErrOffline) {
		t.Fatalf("expected ErrOffline, got %v", err)
	}
	if offline.Ready(ctx) {
		t.Fatal("a closed port is not ready")
	}
}

func TestCommandReportsADisconnectedTab(t *testing.T) {
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	_, err := Command(context.Background(), "ws://127.0.0.1:"+strconv.Itoa(port)+"/devtools/page/x", "Page.reload", nil)
	if err == nil || err.Error() != "Chromium tab disconnected." {
		t.Fatalf("got %v", err)
	}
}

func TestSessionAnswersCallsInTurn(t *testing.T) {
	_, socketURL := fakeChromium(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	session, err := Dial(ctx, socketURL)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, method := range []string{"Page.enable", "Runtime.evaluate"} {
		var result struct {
			Method string `json:"method"`
		}
		if err := session.Call(ctx, method, map[string]int{"n": 1}, &result); err != nil || result.Method != method {
			t.Fatalf("%s: %+v %v", method, result, err)
		}
	}
	if err := session.Call(ctx, "Fail.now", nil, nil); err == nil || err.Error() != "Nope." {
		t.Fatalf("expected the DevTools error, got %v", err)
	}
}
