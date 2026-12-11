package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"futrx.local/catalog/applications/browser/backend/container/internal/devtools"
)

type apiEvents struct {
	actions  []string
	cursors  []string
	activity int
}

func testAPI(overrides func(*api)) (*api, *apiEvents) {
	events := &apiEvents{}
	a := &api{
		authorized: func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer test" },
		loopback:   func(r *http.Request) bool { return r.Header.Get("X-Loopback") == "yes" },
		ports: func(context.Context) ([]Port, error) {
			return []Port{{Port: 9222, Name: "chrome"}}, nil
		},
		tabs: func(_ context.Context, contextID, viewerID string) ([]Tab, error) {
			return []Tab{{ID: "tab-1", Title: contextID, URL: viewerID}}, nil
		},
		sharedContext: func(context.Context) (string, error) { return "shared-context", nil },
		action: func(_ context.Context, request actionRequest, contextID string) (any, error) {
			events.actions = append(events.actions, request.Action+" "+request.ID+" in "+contextID)
			return map[string]bool{"ok": true}, nil
		},
		cursor: func(tab string, x, y float64) {
			raw, _ := json.Marshal([]any{tab, x, y})
			events.cursors = append(events.cursors, string(raw))
		},
		touch: func() { events.activity++ },
	}
	if overrides != nil {
		overrides(a)
	}
	return a, events
}

func call(t *testing.T, a *api, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	a.ServeHTTP(response, request)
	return response
}

var (
	authorized = map[string]string{"Authorization": "Bearer test"}
	inside     = map[string]string{"Authorization": "Bearer test", "X-Loopback": "yes"}
)

func TestAPIAuthorizesAndTouchesActivityFirst(t *testing.T) {
	a, events := testAPI(nil)
	response := call(t, a, "GET", "/api/ports", "", nil)
	if response.Code != 401 || response.Body.String() != `{"error":"Not authorized."}` {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	if response.Header().Get("X-Content-Type-Options") != "nosniff" || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers %v", response.Header())
	}
	if events.activity != 1 {
		t.Fatal("activity was not touched")
	}
}

func TestAPIRoutesPortsAndLoopbackOnlyTabs(t *testing.T) {
	a, _ := testAPI(nil)
	if body := call(t, a, "GET", "/api/ports", "", authorized).Body.String(); body != `[{"port":9222,"name":"chrome"}]` {
		t.Fatalf("ports %s", body)
	}
	if code := call(t, a, "GET", "/api/tabs?viewerId=viewer-1", "", authorized).Code; code != 404 {
		t.Fatalf("tabs from outside the container answered %d", code)
	}
	body := call(t, a, "GET", "/api/tabs?viewerId=viewer-1&tab=tab-1", "", inside).Body.String()
	if body != `[{"id":"tab-1","title":"shared-context","url":"viewer-1","favicon":""}]` {
		t.Fatalf("tabs %s", body)
	}
	body = call(t, a, "GET", "/api/tabs?context=legacy", "", inside).Body.String()
	if !strings.Contains(body, `"url":"legacy"`) {
		t.Fatalf("the legacy context parameter was ignored: %s", body)
	}
}

func TestAPIActionsUseTheSharedContextExceptStart(t *testing.T) {
	a, events := testAPI(nil)
	for _, body := range []string{`{"action":"close","context":"profile-2","id":"tab-2"}`, `{"action":"start"}`} {
		if response := call(t, a, "POST", "/api/action", body, inside); response.Code != 200 {
			t.Fatalf("%s: %d %s", body, response.Code, response.Body)
		}
	}
	if strings.Join(events.actions, "|") != "close tab-2 in shared-context|start  in " {
		t.Fatalf("actions %q", events.actions)
	}
}

func TestAPIForwardsValidCursorEvents(t *testing.T) {
	a, events := testAPI(nil)
	cursor := map[string]string{"Authorization": "Bearer test", "X-Loopback": "yes", "X-Browser-Agent": "cursor"}
	if code := call(t, a, "POST", "/api/agent-cursor?tab=tab-1&type=down&x=12&y=34", "", cursor).Code; code != 204 {
		t.Fatalf("status %d", code)
	}
	call(t, a, "POST", "/api/agent-cursor?tab=tab-1&type=down&x=nope&y=34", "", cursor)
	call(t, a, "POST", "/api/agent-cursor?tab=tab-1&type=up&x=1&y=2", "", cursor)
	if strings.Join(events.cursors, "|") != `["tab-1",12,34]` {
		t.Fatalf("cursors %q", events.cursors)
	}
	if code := call(t, a, "POST", "/api/agent-cursor?tab=tab-1&type=down&x=1&y=2", "", inside).Code; code != 404 {
		t.Fatalf("a cursor without the agent header answered %d", code)
	}
}

func TestAPIKeepsErrorStatusesAndRejectsLargeBodies(t *testing.T) {
	a, _ := testAPI(func(a *api) {
		a.action = func(context.Context, actionRequest, string) (any, error) {
			return nil, statusError{http.StatusConflict, "Conflict."}
		}
	})
	conflict := call(t, a, "POST", "/api/action", "{}", inside)
	if conflict.Code != 409 || conflict.Body.String() != `{"error":"Conflict."}` {
		t.Fatalf("%d %s", conflict.Code, conflict.Body)
	}
	large := call(t, a, "POST", "/api/action", `{"value":"`+strings.Repeat("x", 16_385)+`"}`, inside)
	if large.Code != 413 || large.Body.String() != `{"error":"Request too large."}` {
		t.Fatalf("%d %s", large.Code, large.Body)
	}
	if code := call(t, a, "GET", "/missing", "", authorized).Code; code != 404 {
		t.Fatalf("unknown route answered %d", code)
	}
}

func TestAPIReportsAnOfflineChromium(t *testing.T) {
	a, _ := testAPI(func(a *api) {
		a.ports = func(context.Context) ([]Port, error) { return nil, devtools.ErrOffline }
	})
	response := call(t, a, "GET", "/api/ports", "", authorized)
	if response.Code != 503 || response.Body.String() != `{"error":"Chromium is offline. Choose Try again to start it."}` {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
}

func TestAPIEmptyListsAreArrays(t *testing.T) {
	a, _ := testAPI(func(a *api) {
		a.ports = func(context.Context) ([]Port, error) { return []Port{}, nil }
	})
	if body := call(t, a, "GET", "/api/ports", "", authorized).Body.String(); body != "[]" {
		t.Fatalf("got %s", body)
	}
}
