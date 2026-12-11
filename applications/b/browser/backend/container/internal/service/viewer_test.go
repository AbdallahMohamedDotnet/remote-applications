package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

// socketPair connects a client and a server websocket.Conn over TCP.
func socketPair(t *testing.T) (server, client *websocket.Conn) {
	t.Helper()
	accepted := make(chan *websocket.Conn, 1)
	listener := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, 1<<20)
		if err != nil {
			t.Error(err)
			return
		}
		accepted <- conn
	}))
	t.Cleanup(listener.Close)
	client, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(listener.URL, "http"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	server = <-accepted
	t.Cleanup(func() { server.Close(); client.Close() })
	return server, client
}

type received struct {
	opcode int
	data   string
}

// collect reads a connection in the background.
func collect(conn *websocket.Conn) <-chan received {
	messages := make(chan received, 64)
	go func() {
		for {
			opcode, data, err := conn.ReadMessage()
			if err != nil {
				close(messages)
				return
			}
			messages <- received{opcode, string(data)}
		}
	}()
	return messages
}

func next(t *testing.T, messages <-chan received) received {
	t.Helper()
	select {
	case message := <-messages:
		return message
	case <-time.After(2 * time.Second):
		t.Fatal("no message arrived")
		return received{}
	}
}

func quiet(t *testing.T, messages <-chan received) {
	t.Helper()
	select {
	case message := <-messages:
		t.Fatalf("unexpected message %d %q", message.opcode, message.data)
	case <-time.After(150 * time.Millisecond):
	}
}

// attachedViewer is a viewer attached to tab with an open page. The returned
// channels carry what the drawer and the page receive.
func attachedViewer(t *testing.T, s *Service, tab string) (*viewer, <-chan received, <-chan received) {
	t.Helper()
	drawerServer, drawerClient := socketPair(t)
	chromium, pageClient := socketPair(t)
	v := &viewer{s: s, id: "viewer", conn: drawerServer, nextID: serverIDs, stopPing: make(chan struct{})}
	p := &page{tab: tab, conn: pageClient, open: true, closed: make(chan struct{})}
	s.mu.Lock()
	s.viewers[v] = struct{}{}
	v.page, v.tab = p, tab
	s.nextViewportOrder++
	v.viewportOrder = s.nextViewportOrder
	s.mu.Unlock()
	go v.readPage(p)
	return v, collect(drawerClient), collect(chromium)
}

func TestForwardAllowsOnlyDrawerCommandsToAnOpenPage(t *testing.T) {
	s := New(Config{}, nil)
	v, drawer, page := attachedViewer(t, s, "T")

	v.forward(json.RawMessage(`{"id":3,"method":"Target.createTarget","params":{}}`))
	if got := next(t, drawer).data; got != `{"t":"cdp","m":{"id":3,"error":{"message":"Unsupported drawer command."}}}` {
		t.Fatalf("drawer got %s", got)
	}
	for _, invalid := range []string{`{"id":0,"method":"Page.enable"}`, `{"id":1.5,"method":"Page.enable"}`,
		`{"id":1000000000,"method":"Page.enable"}`, `{"id":"4","method":"Page.enable"}`, `{"id":4,"method":"Page.enable","params":"x"}`, `null`} {
		v.forward(json.RawMessage(invalid))
	}
	quiet(t, drawer)

	v.forward(json.RawMessage(`{"id":4,"method":"Page.enable"}`))
	if got := next(t, page).data; got != `{"id":4,"method":"Page.enable","params":{}}` {
		t.Fatalf("page got %s", got)
	}

	s.mu.Lock()
	v.page.open = false
	s.mu.Unlock()
	v.forward(json.RawMessage(`{"id":5,"method":"Page.enable"}`))
	if got := next(t, drawer).data; got != `{"t":"cdp","m":{"id":5,"error":{"message":"Not connected."}}}` {
		t.Fatalf("drawer got %s", got)
	}
}

func TestOnlyTheNewestViewerSetsATabsViewport(t *testing.T) {
	s := New(Config{}, nil)
	older, olderDrawer, olderPage := attachedViewer(t, s, "T")
	newer, _, newerPage := attachedViewer(t, s, "T")
	metrics := `{"id":7,"method":"Emulation.setDeviceMetricsOverride","params":{"width":800,"height":600}}`

	newer.forward(json.RawMessage(metrics))
	if got := next(t, newerPage).data; !strings.Contains(got, `"width":800`) {
		t.Fatalf("the newest viewer's size was not applied: %s", got)
	}
	older.forward(json.RawMessage(strings.Replace(metrics, "800", "400", 1)))
	if got := next(t, olderDrawer).data; got != `{"t":"cdp","m":{"id":7,"result":{}}}` {
		t.Fatalf("the older viewer was not answered locally: %s", got)
	}
	quiet(t, olderPage)

	// When the newest viewer leaves, the older one's size takes over.
	s.mu.Lock()
	cleanup := newer.detachLocked()
	s.mu.Unlock()
	cleanup()
	if got := next(t, olderPage).data; !strings.Contains(got, `"width":400`) || !strings.Contains(got, `"id":1000000000`) {
		t.Fatalf("the size was not handed back: %s", got)
	}
}

func TestPageMessagesReachTheDrawerExceptServiceReplies(t *testing.T) {
	s := New(Config{}, nil)
	v, drawer, _ := attachedViewer(t, s, "T")
	s.mu.Lock()
	p := v.page
	s.mu.Unlock()

	v.fromPage([]byte(`{"id":1000000003,"result":{}}`), p)
	v.fromPage([]byte(`{"id":9,"result":{"ok":true}}`), p)
	if got := next(t, drawer).data; got != `{"t":"cdp","m":{"id":9,"result":{"ok":true}}}` {
		t.Fatalf("drawer got %s", got)
	}
	v.fromPage([]byte(`{"id":10}`), &page{})
	quiet(t, drawer)
}

func frameEvent(session int, width int, data string) []byte {
	encoded := base64.StdEncoding.EncodeToString([]byte(data))
	return []byte(`{"method":"Page.screencastFrame","params":{"data":"` + encoded + `","sessionId":` +
		string(rune('0'+session)) + `,"metadata":{"deviceWidth":` + string(rune('0'+width)) + `,"deviceHeight":2}}}`)
}

func TestScreencastSendsTheNewestFrameAndAcknowledgesTheRest(t *testing.T) {
	s := New(Config{}, nil)
	v, drawer, chromium := attachedViewer(t, s, "T")
	s.mu.Lock()
	p := v.page
	s.mu.Unlock()

	v.fromPage(frameEvent(1, 1, "first"), p)
	if got := next(t, drawer).data; got != `{"height":2,"t":"frame-viewport","tab":"T","width":1}` {
		t.Fatalf("size %s", got)
	}
	if got := next(t, drawer); got.opcode != websocket.Binary || got.data != "first" {
		t.Fatalf("frame %+v", got)
	}
	if got := next(t, chromium).data; !strings.Contains(got, `"Page.screencastFrameAck","params":{"sessionId":1}`) {
		t.Fatalf("ack %s", got)
	}

	// One frame is in flight: newer frames wait, and beyond two the oldest
	// are acknowledged unseen.
	for session := 2; session <= 5; session++ {
		v.fromPage(frameEvent(session, 1, "frame"+string(rune('0'+session))), p)
	}
	quiet(t, drawer)
	for _, session := range []string{"2", "3"} {
		if got := next(t, chromium).data; !strings.Contains(got, `"sessionId":`+session) {
			t.Fatalf("expected the stale frame %s to be acknowledged, got %s", session, got)
		}
	}

	// The drawer's empty binary message acknowledges the frame in flight.
	v.receive(websocket.Binary, nil)
	if got := next(t, drawer).data; !strings.HasPrefix(got, `{"ackMs":`) {
		t.Fatalf("link report %s", got)
	}
	if got := next(t, drawer); got.opcode != websocket.Binary || got.data != "frame5" {
		t.Fatalf("expected only the newest frame, got %+v", got)
	}
}
