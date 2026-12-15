package hello

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

func statusAs(t *testing.T, b *api, method, path string, caller applications.Caller) int {
	t.Helper()
	response, err := b.Handle(applications.Request{Method: method, Path: path, Caller: caller})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return response.Status
}

func TestDescribeReportsEveryRegisteredRoute(t *testing.T) {
	descriptor, err := newTestBackend(t, t.TempDir(), nil).Describe()
	if err != nil {
		t.Fatal(err)
	}
	if descriptor.APIVersion != applications.APIVersion {
		t.Fatalf("api version = %q", descriptor.APIVersion)
	}
	got := map[string]bool{}
	for _, route := range descriptor.Routes {
		got[route.Method+" "+route.Path] = true
	}
	for _, want := range []string{
		"GET hello", "GET permissions", "POST echo", "GET container", "GET service", "GET visits", "POST visits",
	} {
		if !got[want] {
			t.Errorf("route %q is not described: %v", want, descriptor.Routes)
		}
	}
}

func TestPermissionsListsTheCallersGrantsAndIsNeverNull(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	for _, tc := range []struct {
		name   string
		caller applications.Caller
		want   []any
	}{
		{"granted", applications.Caller{Permissions: []string{"inspect", "count-visits"}}, []any{"inspect", "count-visits"}},
		{"none", applications.Caller{}, []any{}},
	} {
		response, err := b.Handle(applications.Request{Method: "GET", Path: "permissions", Caller: tc.caller})
		if err != nil || response.Status != http.StatusOK {
			t.Fatalf("%s: %v, status %d", tc.name, err, response.Status)
		}
		var body map[string]any
		if err := json.Unmarshal(response.Body, &body); err != nil {
			t.Fatal(err)
		}
		got, ok := body["permissions"].([]any)
		if !ok || len(got) != len(tc.want) {
			t.Fatalf("%s: permissions = %#v, want %v", tc.name, body["permissions"], tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: permissions = %v, want %v", tc.name, got, tc.want)
			}
		}
	}
}

func TestCountingAVisitRequiresCountVisits(t *testing.T) {
	dataDir := t.TempDir()
	emitter := &recordingEventEmitter{}
	b := newTestBackendWithEvents(t, dataDir, nil, emitter)

	for _, caller := range []applications.Caller{{}, {Permissions: []string{"inspect"}}} {
		if got := statusAs(t, b, "POST", "visits", caller); got != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", got)
		}
	}
	if len(emitter.recorded()) != 0 {
		t.Fatal("a refused count published an event")
	}
	if _, err := os.Stat(filepath.Join(dataDir, "visits.json")); !os.IsNotExist(err) {
		t.Fatalf("a refused count wrote the counter file: %v", err)
	}
	if got := call(t, b, "GET", "visits")["visits"]; got != float64(0) {
		t.Fatalf("visits = %v after refusals, want 0", got)
	}

	granted := applications.Caller{Permissions: []string{"count-visits"}}
	if got := statusAs(t, b, "POST", "visits", granted); got != http.StatusOK {
		t.Fatalf("status = %d, want 200", got)
	}
	if got := call(t, b, "GET", "visits")["visits"]; got != float64(1) {
		t.Fatalf("visits = %v, want 1", got)
	}
}

func TestInspectionRequiresInspectBeforeAnyLXDOrServiceCall(t *testing.T) {
	emitter := &recordingEventEmitter{}
	b := newTestBackendWithEvents(t, t.TempDir(), nil, emitter)
	b.instance.ContainerName = "futrx-app-test"
	b.instance.ExternalPort = 4781
	inspected := 0
	b.inspectContainer = func(string) (containerFacts, error) { inspected++; return containerFacts{}, nil }
	b.inspectService = func(int) (serviceHealth, error) { inspected++; return serviceHealth{}, nil }

	for _, path := range []string{"container", "service"} {
		for _, caller := range []applications.Caller{{}, {Permissions: []string{"count-visits"}}} {
			if got := statusAs(t, b, "GET", path, caller); got != http.StatusForbidden {
				t.Fatalf("%s status = %d, want 403", path, got)
			}
		}
	}
	if inspected != 0 {
		t.Fatalf("inspectors ran %d times for refused callers", inspected)
	}
	if len(emitter.recorded()) != 0 {
		t.Fatal("a refused inspection published an event")
	}

	granted := applications.Caller{Permissions: []string{"inspect"}}
	for _, path := range []string{"container", "service"} {
		if got := statusAs(t, b, "GET", path, granted); got != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, got)
		}
	}
	if inspected != 2 {
		t.Fatalf("inspectors ran %d times, want 2", inspected)
	}
}

func TestRefusalNamesTheMissingAction(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	response, err := b.Handle(applications.Request{Method: "POST", Path: "visits"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(response.Body), `requires the \"count-visits\" permission`) {
		t.Fatalf("body = %s", response.Body)
	}
}
