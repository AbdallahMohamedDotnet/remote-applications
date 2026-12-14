package tests

import (
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applicationtest"
)

func TestBackendBuildsAndDescribesRoutes(t *testing.T) {
	applicationtest.BackendRoutes(t, "hello-permissions", []string{
		"GET hello", "GET permissions", "GET visits", "POST visits", "POST visits/reset",
	})
}
