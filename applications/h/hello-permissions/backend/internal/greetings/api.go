package greetings

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

// Permission actions declared in application.json. Remote registers them as
// app.hello-permissions.<action>. use and host-use are reserved and enforced
// by Remote before a request reaches this backend, so only the finer actions
// are checked here.
const (
	actionCountVisits = "count-visits"
	actionResetVisits = "reset-visits"
)

// API serves the Hello Permissions routes.
type API struct {
	router *applications.Router
	events Events

	mu       sync.Mutex
	instance applications.Instance
	visits   int
}

var _ applications.Backend = (*API)(nil)

// New builds the backend with the event publisher supplied by main.
func New(events Events) *API {
	a := &API{router: applications.NewRouter(), events: events}
	a.router.GET("hello", "Greet the calling user", a.hello)
	a.router.GET("permissions", "List the actions the caller holds on this installation", a.permissions)
	a.router.GET("visits", "Report how many greetings this install has served", a.readVisits)
	a.router.POST("visits", "Count one greeting (requires count-visits)", a.countVisit)
	a.router.POST("visits/reset", "Reset the greeting counter (requires reset-visits)", a.resetVisits)
	return a
}

func (a *API) Describe() (applications.Descriptor, error) {
	return applications.Descriptor{
		APIVersion: applications.APIVersion,
		Routes:     a.router.Routes(),
	}, nil
}

func (a *API) Init(instance applications.Instance) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.instance = instance
	a.visits = readVisits(instance.DataDir)
	return nil
}

func (a *API) Handle(request applications.Request) (applications.Response, error) {
	return a.router.Serve(request), nil
}

// forbidden is the refusal for a caller who lacks a declared action. Handlers
// call it before any side effect.
func forbidden(action string) applications.Response {
	return applications.Errorf(http.StatusForbidden, "requires the %q permission", action)
}

func (a *API) hello(request applications.Request) applications.Response {
	a.mu.Lock()
	defer a.mu.Unlock()
	who := request.Caller.Email
	if who == "" {
		who = "there"
	}
	greeting := a.instance.Env["HELLO_GREETING"]
	if greeting == "" {
		greeting = "Hello"
	}
	return applications.JSON(http.StatusOK, map[string]any{
		"message": fmt.Sprintf("%s, %s.", greeting, who),
		"scope":   a.instance.Scope,
		"project": a.instance.ProjectID,
		"visits":  a.visits,
	})
}

// permissions reports the caller's granted actions. Remote's UI extensions do
// not receive them, so the panel asks the backend. The list is never null.
func (a *API) permissions(request applications.Request) applications.Response {
	granted := make([]string, 0, len(request.Caller.Permissions))
	granted = append(granted, request.Caller.Permissions...)
	return applications.JSON(http.StatusOK, map[string]any{"permissions": granted})
}

func (a *API) readVisits(applications.Request) applications.Response {
	a.mu.Lock()
	defer a.mu.Unlock()
	return applications.JSON(http.StatusOK, map[string]int{"visits": a.visits})
}

func (a *API) countVisit(request applications.Request) applications.Response {
	if !request.Caller.Can(actionCountVisits) {
		return forbidden(actionCountVisits)
	}
	a.mu.Lock()
	a.visits++
	visits := a.visits
	persistErr := writeVisits(a.instance.DataDir, visits)
	a.mu.Unlock()

	var warnings []string
	if persistErr != nil {
		// The count is right in memory; only its survival of a restart is lost.
		warnings = append(warnings, fmt.Sprintf("not persisted: %v", persistErr))
	}
	// Never hold the counter lock while emitting into core.
	if err := a.events.Greeted(visits); err != nil {
		warnings = append(warnings, fmt.Sprintf("event not published: %v", err))
	}
	body := map[string]any{"visits": visits}
	if len(warnings) > 0 {
		body["warning"] = strings.Join(warnings, "; ")
	}
	return applications.JSON(http.StatusOK, body)
}

func (a *API) resetVisits(request applications.Request) applications.Response {
	if !request.Caller.Can(actionResetVisits) {
		return forbidden(actionResetVisits)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.visits = 0
	body := map[string]any{"visits": 0}
	if err := writeVisits(a.instance.DataDir, 0); err != nil {
		body["warning"] = fmt.Sprintf("not persisted: %v", err)
	}
	return applications.JSON(http.StatusOK, body)
}
