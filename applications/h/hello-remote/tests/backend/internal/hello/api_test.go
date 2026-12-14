package hello

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	appEvents "futrx.local/catalog/applications/hello-remote/backend/internal/events"
	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

// allActions is every action application.json declares beyond the reserved use.
var allActions = []string{"count-visits", "inspect"}

type recordingEventEmitter struct {
	mu           sync.Mutex
	publications []applications.Publication
	err          error
}

func (p *recordingEventEmitter) Emit(publication applications.Publication) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	publication.Payload = append(json.RawMessage(nil), publication.Payload...)
	p.publications = append(p.publications, publication)
	return p.err
}

func (p *recordingEventEmitter) recorded() []applications.Publication {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]applications.Publication(nil), p.publications...)
}

// A backend is ordinary Go in the repository's module, so it is tested like
// ordinary Go: build the backend, hand it an Instance the way the host would,
// and call Handle. Nothing here needs a server, a container, or the backend
// host.
func newTestBackend(t *testing.T, dataDir string, env map[string]string) *api {
	return newTestBackendWithEvents(t, dataDir, env, &recordingEventEmitter{})
}

func newTestBackendWithEvents(
	t *testing.T,
	dataDir string,
	env map[string]string,
	events applications.EventEmitter,
) *api {
	t.Helper()
	b := handler(
		appEvents.NewGreetings(events),
		appEvents.NewInspections(events),
	)
	if err := b.Init(applications.Instance{
		ID: "test", ApplicationID: "hello-remote", Scope: "global",
		DataDir: dataDir, Env: env,
	}); err != nil {
		t.Fatalf("init: %v", err)
	}
	return b
}

func TestContainerReportsTheInstalledContainer(t *testing.T) {
	emitter := &recordingEventEmitter{}
	b := newTestBackendWithEvents(t, t.TempDir(), nil, emitter)
	b.instance.ContainerName = "futrx-app-test"
	b.inspectContainer = func(name string) (containerFacts, error) {
		if name != "futrx-app-test" {
			t.Fatalf("container name = %q, want futrx-app-test", name)
		}
		return containerFacts{Hostname: "hello", OperatingSystem: "Ubuntu 24.04 LTS", CPUCount: 4}, nil
	}

	body := call(t, b, "GET", "container")
	if got := body["name"]; got != "futrx-app-test" {
		t.Errorf("name = %v, want futrx-app-test", got)
	}
	if got := body["operatingSystem"]; got != "Ubuntu 24.04 LTS" {
		t.Errorf("operatingSystem = %v, want Ubuntu 24.04 LTS", got)
	}
	if got := body["cpuCount"]; got != float64(4) {
		t.Errorf("cpuCount = %v, want 4", got)
	}
	publications := emitter.recorded()
	if len(publications) != 1 {
		t.Fatalf("publications = %d, want 1", len(publications))
	}
	publication := publications[0]
	if publication.Publisher != "inspections" ||
		publication.Event != "container-inspected" || publication.Version != 1 {
		t.Fatalf("publication identity = %+v", publication)
	}
	var payload map[string]string
	if err := json.Unmarshal(publication.Payload, &payload); err != nil {
		t.Fatalf("decode publication payload: %v", err)
	}
	if payload["container"] != "futrx-app-test" || payload["hostname"] != "hello" {
		t.Fatalf("publication payload = %v", payload)
	}
}

func TestServiceReportsTheSupervisedContainerService(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	b.instance.Service = "hello-remote"
	b.instance.InternalPort = 4780
	b.instance.ExternalPort = 4781
	b.inspectService = func(port int) (serviceHealth, error) {
		if port != 4781 {
			t.Fatalf("service port = %d, want 4781", port)
		}
		return serviceHealth{
			Status:             "ok",
			Message:            "Hello from the container service.",
			Version:            "build-id",
			ProvisionedVersion: "14",
		}, nil
	}

	body := call(t, b, "GET", "service")
	if got := body["service"]; got != "hello-remote" {
		t.Errorf("service = %v, want hello-remote", got)
	}
	if got := body["internalPort"]; got != float64(4780) {
		t.Errorf("internal port = %v, want 4780", got)
	}
	if got := body["externalPort"]; got != float64(4781) {
		t.Errorf("external port = %v, want 4781", got)
	}
	if got := body["provisionedVersion"]; got != "14" {
		t.Errorf("provisionedVersion = %v, want 14", got)
	}
}

func call(t *testing.T, b *api, method, path string) map[string]any {
	t.Helper()
	response, err := b.Handle(applications.Request{
		Method: method,
		Path:   path,
		Caller: applications.Caller{Email: "user@example.com", Permissions: allActions},
	})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	if response.Status != http.StatusOK {
		t.Fatalf("%s %s status = %d, want 200: %s", method, path, response.Status, response.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatalf("decode %s %s: %v", method, path, err)
	}
	return body
}

func TestHelloUsesInstallGreetingAndCaller(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), map[string]string{"HELLO_GREETING": "Good morning"})

	if got, want := call(t, b, "GET", "hello")["message"], "Good morning, user@example.com."; got != want {
		t.Errorf("message = %v, want %v", got, want)
	}
}

func TestEchoShowsFrontendRequestOptions(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	response, err := b.Handle(applications.Request{
		Method:  http.MethodPost,
		Path:    "echo",
		Query:   map[string][]string{"source": {"frontend-showcase"}},
		Headers: map[string][]string{"X-Hello-Remote": {"frontend-showcase"}},
		Body:    []byte(`{"message":"hello"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		Method  string              `json:"method"`
		Query   map[string][]string `json:"query"`
		Headers map[string][]string `json:"headers"`
		Body    map[string]string   `json:"body"`
	}
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body.Method != http.MethodPost || body.Query["source"][0] != "frontend-showcase" ||
		body.Headers["X-Hello-Remote"][0] != "frontend-showcase" || body.Body["message"] != "hello" {
		t.Fatalf("echo response = %+v", body)
	}
}

// The counter is what shows DataDir doing its job: the process a user's first
// call started is not the process their next one reaches, because a stop, a
// crash, or a server restart is repaired lazily. Only what reached the
// directory survives that.
func TestVisitsSurviveANewProcess(t *testing.T) {
	dataDir := t.TempDir()
	first := newTestBackend(t, dataDir, nil)
	call(t, first, "POST", "visits")
	call(t, first, "POST", "visits")

	restarted := newTestBackend(t, dataDir, nil)
	if got := call(t, restarted, "GET", "visits")["visits"]; got != float64(2) {
		t.Errorf("visits after restart = %v, want 2", got)
	}
}

func TestVisitsWithoutADataDirStillAnswer(t *testing.T) {
	b := newTestBackend(t, "", nil)

	body := call(t, b, "POST", "visits")
	if got := body["visits"]; got != float64(1) {
		t.Errorf("visits = %v, want 1", got)
	}
	if body["warning"] == nil {
		t.Error("expected a warning explaining the count was not persisted")
	}
}

func TestGreetingVisitEmitsTheDeclaredEvent(t *testing.T) {
	emitter := &recordingEventEmitter{}
	b := newTestBackendWithEvents(t, t.TempDir(), nil, emitter)

	body := call(t, b, http.MethodPost, "visits")
	if body["warning"] != nil {
		t.Fatalf("successful greeting warning = %v", body["warning"])
	}
	publications := emitter.recorded()
	if len(publications) != 1 {
		t.Fatalf("publications = %d, want 1", len(publications))
	}
	publication := publications[0]
	if publication.Publisher != "greetings" || publication.Event != "greeted" ||
		publication.Version != 1 {
		t.Fatalf("publication identity = %+v", publication)
	}
	var payload map[string]int
	if err := json.Unmarshal(publication.Payload, &payload); err != nil {
		t.Fatalf("decode publication payload: %v", err)
	}
	if payload["visits"] != 1 {
		t.Fatalf("publication payload = %v, want visits 1", payload)
	}
}

func TestGreetingVisitSucceedsWhenPublicationFails(t *testing.T) {
	b := newTestBackendWithEvents(
		t,
		t.TempDir(),
		nil,
		&recordingEventEmitter{err: errors.New("bus unavailable")},
	)

	body := call(t, b, http.MethodPost, "visits")
	if body["visits"] != float64(1) {
		t.Fatalf("visits = %v, want 1", body["visits"])
	}
	warning, _ := body["warning"].(string)
	if !strings.Contains(warning, "event not published: bus unavailable") {
		t.Fatalf("warning = %q", warning)
	}
}

func TestBackendDoesNotOwnEventRuntimeContracts(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	if _, ok := any(b).(applications.EventEmitter); ok {
		t.Fatal("backend unexpectedly implements applications.EventEmitter")
	}
	if _, ok := any(b).(applications.EventSubscriber); ok {
		t.Fatal("backend unexpectedly implements applications.EventSubscriber")
	}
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

func TestHelloAddressesAnAnonymousCaller(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), map[string]string{"HELLO_GREETING": "Hello"})
	response, err := b.Handle(applications.Request{Method: http.MethodGet, Path: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body["message"] != "Hello, there." {
		t.Fatalf("message = %v", body["message"])
	}
}

func TestContainerRefusesAnInstallWithoutAContainer(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	if status := status(t, b, "GET", "container"); status != http.StatusConflict {
		t.Fatalf("status = %d, want 409", status)
	}
}

func TestContainerReportsAFailedInspectionAsBadGateway(t *testing.T) {
	emitter := &recordingEventEmitter{}
	b := newTestBackendWithEvents(t, t.TempDir(), nil, emitter)
	b.instance.ContainerName = "futrx-app-test"
	b.inspectContainer = func(string) (containerFacts, error) { return containerFacts{}, errors.New("lxc exec failed") }

	if status := status(t, b, "GET", "container"); status != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", status)
	}
	if len(emitter.recorded()) != 0 {
		t.Fatal("a failed inspection published an event")
	}
}

func TestContainerInspectionSucceedsWhenPublicationFails(t *testing.T) {
	b := newTestBackendWithEvents(t, t.TempDir(), nil, &recordingEventEmitter{err: errors.New("bus unavailable")})
	b.instance.ContainerName = "futrx-app-test"
	b.inspectContainer = func(string) (containerFacts, error) { return containerFacts{Hostname: "hello"}, nil }

	warning, _ := call(t, b, "GET", "container")["warning"].(string)
	if !strings.Contains(warning, "event not published: bus unavailable") {
		t.Fatalf("warning = %q", warning)
	}
}

func TestServiceRefusesAnInstallWithoutAPort(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	if status := status(t, b, "GET", "service"); status != http.StatusConflict {
		t.Fatalf("status = %d, want 409", status)
	}
}

func TestServiceReportsAnUnreachableServiceAsBadGateway(t *testing.T) {
	b := newTestBackend(t, t.TempDir(), nil)
	b.instance.ExternalPort = 4781
	b.inspectService = func(int) (serviceHealth, error) { return serviceHealth{}, errors.New("connection refused") }
	if status := status(t, b, "GET", "service"); status != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", status)
	}
}

func TestReadServiceHealthDecodesTheServiceResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"status":"ok","message":"hi","version":"v","provisionedVersion":"1"}`))
	}))
	defer server.Close()

	health, err := readServiceHealth(serverPort(t, server))
	if err != nil || health.Status != "ok" || health.ProvisionedVersion != "1" {
		t.Fatalf("health = %+v, %v", health, err)
	}
}

func TestReadServiceHealthRejectsBadResponses(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer failing.Close()
	if _, err := readServiceHealth(serverPort(t, failing)); err == nil {
		t.Fatal("a failing service was accepted")
	}

	garbled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer garbled.Close()
	if _, err := readServiceHealth(serverPort(t, garbled)); err == nil {
		t.Fatal("an undecodable response was accepted")
	}

	closed := httptest.NewServer(http.NotFoundHandler())
	port := serverPort(t, closed)
	closed.Close()
	if _, err := readServiceHealth(port); err == nil {
		t.Fatal("a closed service was accepted")
	}
}

func TestReadContainerFactsRunsTheInspectorThroughLXC(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"[ \"$1 $3 $4\" = \"exec -- /usr/local/bin/hello-remote-info\" ] || exit 9\n" +
		"echo '{\"hostname\":\"hello\",\"cpuCount\":2}'\n"
	if err := os.WriteFile(filepath.Join(bin, "lxc"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	facts, err := readContainerFacts("futrx-app-test")
	if err != nil || facts.Hostname != "hello" || facts.CPUCount != 2 {
		t.Fatalf("facts = %+v, %v", facts, err)
	}
}

func TestReadContainerFactsReportsInspectorFailures(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if _, err := readContainerFacts("c"); err == nil {
		t.Fatal("a missing lxc was accepted")
	}

	write := func(body string) {
		if err := os.WriteFile(filepath.Join(bin, "lxc"), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write("echo boom; exit 1")
	if _, err := readContainerFacts("c"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("exit failure = %v", err)
	}
	write("echo not-json")
	if _, err := readContainerFacts("c"); err == nil || !strings.Contains(err.Error(), "decode container response") {
		t.Fatalf("decode failure = %v", err)
	}
}

func TestVisitsToleratesAnUnreadableCounterFile(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "visits.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := call(t, newTestBackend(t, dataDir, nil), "GET", "visits")["visits"]; got != float64(0) {
		t.Fatalf("visits = %v, want 0", got)
	}
}

func status(t *testing.T, b *api, method, path string) int {
	t.Helper()
	return statusAs(t, b, method, path, applications.Caller{Permissions: allActions})
}

func statusAs(t *testing.T, b *api, method, path string, caller applications.Caller) int {
	t.Helper()
	response, err := b.Handle(applications.Request{Method: method, Path: path, Caller: caller})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return response.Status
}

func serverPort(t *testing.T, server *httptest.Server) int {
	t.Helper()
	_, raw, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatal(err)
	}
	return port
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
