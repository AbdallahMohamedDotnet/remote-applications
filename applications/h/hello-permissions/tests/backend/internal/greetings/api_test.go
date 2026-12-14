package greetings

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

type recordingEvents struct {
	visits []int
	err    error
}

func (e *recordingEvents) Greeted(visits int) error {
	e.visits = append(e.visits, visits)
	return e.err
}

func newBackend(t *testing.T, dataDir string, events Events) *API {
	t.Helper()
	a := New(events)
	err := a.Init(applications.Instance{
		Scope:   "global",
		DataDir: dataDir,
		Env:     map[string]string{"HELLO_GREETING": "Howdy"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func call(t *testing.T, a *API, method, path string, caller applications.Caller) applications.Response {
	t.Helper()
	response, err := a.Handle(applications.Request{Method: method, Path: path, Caller: caller})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func decode(t *testing.T, response applications.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatalf("body %q: %v", response.Body, err)
	}
	return body
}

func holder(actions ...string) applications.Caller {
	return applications.Caller{Email: "member@example.com", Permissions: actions}
}

func TestDescribeReportsEveryRoute(t *testing.T) {
	descriptor, err := newBackend(t, t.TempDir(), &recordingEvents{}).Describe()
	if err != nil {
		t.Fatal(err)
	}
	if descriptor.APIVersion != applications.APIVersion || len(descriptor.Routes) != 5 {
		t.Fatalf("descriptor = %+v", descriptor)
	}
}

func TestHelloGreetsCallerAndFallsBack(t *testing.T) {
	a := newBackend(t, t.TempDir(), &recordingEvents{})
	body := decode(t, call(t, a, "GET", "hello", holder()))
	if body["message"] != "Howdy, member@example.com." || body["scope"] != "global" {
		t.Fatalf("hello = %v", body)
	}

	bare := New(&recordingEvents{})
	if err := bare.Init(applications.Instance{}); err != nil {
		t.Fatal(err)
	}
	body = decode(t, call(t, bare, "GET", "hello", applications.Caller{}))
	if body["message"] != "Hello, there." {
		t.Fatalf("default greeting = %v", body["message"])
	}
}

func TestPermissionsRouteListsGrantedActionsAndNeverNull(t *testing.T) {
	a := newBackend(t, t.TempDir(), &recordingEvents{})

	response := call(t, a, "GET", "permissions", applications.Caller{})
	if !strings.Contains(string(response.Body), `"permissions":[]`) {
		t.Fatalf("empty caller body = %s, want an empty list", response.Body)
	}

	response = call(t, a, "GET", "permissions", holder("use", "count-visits"))
	granted, _ := decode(t, response)["permissions"].([]any)
	if len(granted) != 2 || granted[0] != "use" || granted[1] != "count-visits" {
		t.Fatalf("permissions = %v", granted)
	}
}

func TestCountVisitRequiresCountVisitsAndHasNoSideEffectWhenDenied(t *testing.T) {
	dir := t.TempDir()
	events := &recordingEvents{}
	a := newBackend(t, dir, events)

	for _, caller := range []applications.Caller{
		{},
		holder("use", "host-use", "reset-visits"),
		{Email: "root@example.com", IsAdmin: true},
	} {
		response := call(t, a, "POST", "visits", caller)
		if response.Status != http.StatusForbidden {
			t.Fatalf("caller %+v status = %d, want 403", caller, response.Status)
		}
	}
	if len(events.visits) != 0 {
		t.Fatalf("denied calls published %v", events.visits)
	}
	if _, err := os.Stat(filepath.Join(dir, visitsFile)); !os.IsNotExist(err) {
		t.Fatalf("denied calls persisted a counter: %v", err)
	}
	if got := decode(t, call(t, a, "GET", "visits", applications.Caller{}))["visits"]; got != float64(0) {
		t.Fatalf("visits = %v, want 0", got)
	}
}

func TestCountVisitIncrementsPersistsAndPublishes(t *testing.T) {
	dir := t.TempDir()
	events := &recordingEvents{}
	a := newBackend(t, dir, events)

	counter := holder("count-visits")
	call(t, a, "POST", "visits", counter)
	response := call(t, a, "POST", "visits", counter)
	body := decode(t, response)
	if response.Status != http.StatusOK || body["visits"] != float64(2) || body["warning"] != nil {
		t.Fatalf("count = %d %v", response.Status, body)
	}
	if len(events.visits) != 2 || events.visits[1] != 2 {
		t.Fatalf("published = %v", events.visits)
	}

	restarted := newBackend(t, dir, &recordingEvents{})
	if got := decode(t, call(t, restarted, "GET", "visits", applications.Caller{}))["visits"]; got != float64(2) {
		t.Fatalf("visits after restart = %v, want 2", got)
	}
}

func TestCountVisitSucceedsWithWarningsWhenSecondaryEffectsFail(t *testing.T) {
	events := &recordingEvents{err: errors.New("bus down")}
	a := newBackend(t, filepath.Join(t.TempDir(), "missing", "dir"), events)

	response := call(t, a, "POST", "visits", holder("count-visits"))
	body := decode(t, response)
	warning, _ := body["warning"].(string)
	if response.Status != http.StatusOK || body["visits"] != float64(1) ||
		!strings.Contains(warning, "not persisted") || !strings.Contains(warning, "event not published") {
		t.Fatalf("count = %d %v", response.Status, body)
	}
}

func TestResetVisitsRequiresResetVisitsAndHasNoSideEffectWhenDenied(t *testing.T) {
	dir := t.TempDir()
	a := newBackend(t, dir, &recordingEvents{})
	call(t, a, "POST", "visits", holder("count-visits"))
	call(t, a, "POST", "visits", holder("count-visits"))

	for _, caller := range []applications.Caller{{}, holder("count-visits"), {IsAdmin: true}} {
		if status := call(t, a, "POST", "visits/reset", caller).Status; status != http.StatusForbidden {
			t.Fatalf("caller %+v status = %d, want 403", caller, status)
		}
	}
	if got := decode(t, call(t, a, "GET", "visits", applications.Caller{}))["visits"]; got != float64(2) {
		t.Fatalf("denied reset changed visits to %v", got)
	}
	if got := readVisits(dir); got != 2 {
		t.Fatalf("denied reset changed stored visits to %d", got)
	}
}

func TestResetVisitsZeroesAndPersists(t *testing.T) {
	dir := t.TempDir()
	a := newBackend(t, dir, &recordingEvents{})
	call(t, a, "POST", "visits", holder("count-visits"))

	response := call(t, a, "POST", "visits/reset", holder("reset-visits"))
	if response.Status != http.StatusOK || decode(t, response)["visits"] != float64(0) {
		t.Fatalf("reset = %d %s", response.Status, response.Body)
	}
	if got := readVisits(dir); got != 0 {
		t.Fatalf("stored visits = %d, want 0", got)
	}

	unwritable := newBackend(t, filepath.Join(dir, "missing", "dir"), &recordingEvents{})
	body := decode(t, call(t, unwritable, "POST", "visits/reset", holder("reset-visits")))
	if body["warning"] == nil {
		t.Fatalf("reset without storage = %v, want a warning", body)
	}
}

func TestReadVisitsToleratesMissingAndCorruptState(t *testing.T) {
	if got := readVisits(""); got != 0 {
		t.Fatalf("no data dir = %d", got)
	}
	dir := t.TempDir()
	if got := readVisits(dir); got != 0 {
		t.Fatalf("no file = %d", got)
	}
	if err := os.WriteFile(filepath.Join(dir, visitsFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readVisits(dir); got != 0 {
		t.Fatalf("corrupt file = %d", got)
	}
	if err := writeVisits("", 1); err == nil {
		t.Fatal("writeVisits without a data dir succeeded")
	}
}
