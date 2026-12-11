package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	maxActionBodyBytes = 16_384
	apiTimeout         = 2 * time.Minute
)

// statusError is an error with its own HTTP status; others are 503.
type statusError struct {
	status  int
	message string
}

func (e statusError) Error() string { return e.message }

// api is the service's HTTP API. Agents in the container use it through the
// `browser` command; it lists local web servers to anyone with the token.
type api struct {
	authorized    func(*http.Request) bool
	loopback      func(*http.Request) bool
	ports         func(context.Context) ([]Port, error)
	tabs          func(ctx context.Context, contextID, viewerID string) ([]Tab, error)
	sharedContext func(context.Context) (string, error)
	action        func(ctx context.Context, request actionRequest, contextID string) (any, error)
	cursor        func(tab string, x, y float64)
	touch         func()
}

func (a *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.touch()
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if !a.authorized(r) {
		writeJSON(w, http.StatusUnauthorized, errorBody("Not authorized."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), apiTimeout)
	defer cancel()
	result, err := a.route(ctx, w, r)
	switch {
	case errors.Is(err, errNotFound):
		writeJSON(w, http.StatusNotFound, errorBody("Route not found."))
	case err != nil:
		status := http.StatusServiceUnavailable
		var withStatus statusError
		if errors.As(err, &withStatus) {
			status = withStatus.status
		}
		writeJSON(w, status, errorBody(err.Error()))
	case result != nil:
		writeJSON(w, http.StatusOK, result)
	}
}

var errNotFound = errors.New("route not found")

// route returns the response body, or nil when it has already responded.
func (a *api) route(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
	query := r.URL.Query()
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/ports":
		return a.ports(ctx)
	case r.Method == http.MethodGet && r.URL.Path == "/api/tabs" && a.loopback(r):
		viewerID := query.Get("viewerId")
		if !query.Has("viewerId") {
			viewerID = query.Get("context")
		}
		contextID, err := a.sharedContext(ctx)
		if err != nil {
			return nil, err
		}
		return a.tabs(ctx, contextID, viewerID)
	case r.Method == http.MethodPost && r.URL.Path == "/api/agent-cursor" && a.loopback(r) &&
		r.Header.Get("X-Browser-Agent") == "cursor":
		x, xErr := strconv.ParseFloat(query.Get("x"), 64)
		y, yErr := strconv.ParseFloat(query.Get("y"), 64)
		if query.Get("type") == "down" && xErr == nil && yErr == nil {
			a.cursor(query.Get("tab"), x, y)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil, nil
	case r.Method == http.MethodPost && r.URL.Path == "/api/action" && a.loopback(r):
		body, err := io.ReadAll(io.LimitReader(r.Body, maxActionBodyBytes+1))
		if err != nil {
			return nil, err
		}
		if len(body) > maxActionBodyBytes {
			return nil, statusError{http.StatusRequestEntityTooLarge, "Request too large."}
		}
		if len(body) == 0 {
			body = []byte("{}")
		}
		if !json.Valid(body) {
			return nil, errors.New("The request body is not JSON.")
		}
		request := parseAction(body)
		contextID := ""
		if request.Action != "start" {
			if contextID, err = a.sharedContext(ctx); err != nil {
				return nil, err
			}
		}
		return a.action(ctx, request, contextID)
	}
	return nil, errNotFound
}

func errorBody(message string) map[string]string {
	return map[string]string{"error": message}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	encoded, err := json.Marshal(value)
	if err != nil {
		status, encoded = http.StatusInternalServerError, []byte(`{"error":"Could not encode the response."}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(encoded)
}
