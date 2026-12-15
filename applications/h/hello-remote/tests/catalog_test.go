package tests

import (
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applicationtest"
)

func TestBackendBuildsAndDescribesRoutes(t *testing.T) {
	applicationtest.BackendRoutes(t, "hello-remote", []string{
		"GET container", "GET hello", "GET permissions", "GET service", "GET visits", "POST echo", "POST visits",
	})
}

func TestContainerCommandsBuildIndependently(t *testing.T) {
	script, ok := applicationtest.Registry(t).Script("hello-remote")
	if !ok {
		t.Fatal("missing generated install script")
	}
	for _, command := range []string{"hello-remote-info", "hello-remote-service"} {
		t.Run(command, func(t *testing.T) { applicationtest.BuildContainer(t, script, command) })
	}
}
