package hello

import (
	"net/http"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

// Permission actions declared in application.json. Remote registers them as
// app.hello-remote.<action>. project-use is reserved and enforced by Remote
// before a request reaches this backend, so only the finer actions are checked
// here.
const (
	actionCountVisits = "count-visits"
	actionInspect     = "inspect"
)

// forbidden is the refusal for a caller who lacks a declared action. Handlers
// call it before any side effect or call into the container.
func forbidden(action string) applications.Response {
	return applications.Errorf(http.StatusForbidden, "requires the %q permission", action)
}

// permissions reports the actions the caller holds. Remote's UI extensions do
// not receive them, so the panel asks the backend. The list is never null.
func (b *api) permissions(request applications.Request) applications.Response {
	granted := make([]string, 0, len(request.Caller.Permissions))
	granted = append(granted, request.Caller.Permissions...)
	return applications.JSON(http.StatusOK, map[string]any{"permissions": granted})
}
