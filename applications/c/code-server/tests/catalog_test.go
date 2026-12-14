package tests

import (
	"strings"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applicationtest"
)

func TestBackendBuildsAndDescribesRoutes(t *testing.T) {
	applicationtest.BackendRoutes(t, "code-server", []string{"GET settings", "POST settings"})
}

func TestSettingsCommandBuildsBeforeMigration(t *testing.T) {
	script, ok := applicationtest.Registry(t).Script("code-server")
	if !ok {
		t.Fatal("missing installer")
	}
	build := strings.Index(string(script), "'./cmd/code-server-settings'")
	migrate := strings.Index(string(script), "/usr/local/bin/code-server-settings migrate")
	if build < 0 || migrate <= build {
		t.Fatal("install must build code-server-settings before migrating")
	}
	applicationtest.BuildContainer(t, script, "code-server-settings")
}
