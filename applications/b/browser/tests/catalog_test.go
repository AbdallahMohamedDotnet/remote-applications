package tests

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applicationtest"
)

func TestBrowserCatalogEntry(t *testing.T) {
	registry := applicationtest.Registry(t)
	app, ok := registry.Get("browser")
	if !ok {
		t.Fatal("missing Browser catalog entry")
	}
	if !app.SupportsScope("project") || !app.SupportsScope("global") || !app.GloballyInstalledInsideContainers {
		t.Fatalf("unexpected scopes: %v (inside containers: %v)", app.Scopes, app.GloballyInstalledInsideContainers)
	}
	// Both programs come from backend/container/; nothing is bundled in infra/.
	if app.Container == nil || app.Container.SourceDigest == "" || !slices.Equal(app.Container.Commands, []string{"browser", "remote-browser"}) {
		t.Fatalf("unexpected container build: %+v", app.Container)
	}
	if app.Service == nil || !slices.Equal(app.Service.Command, []string{"/usr/local/bin/remote-browser", "serve"}) {
		t.Fatalf("the service must run the built program: %+v", app.Service)
	}
	if app.Socket == nil || app.Socket.Port != 8856 {
		t.Fatalf("the drawer's socket relay must reach the service port: %+v", app.Socket)
	}
	if app.Preinstall != "infra/preinstall.sh" || app.Uninstall != "infra/uninstall.sh" {
		t.Fatalf("preinstall %q, uninstall %q", app.Preinstall, app.Uninstall)
	}
	if app.Backend == nil || !app.Backend.Background {
		t.Fatalf("the ticket backend must be restored in the background: %+v", app.Backend)
	}
}

func TestBrowserInstallerBuildsItsProgramsWithoutAPayload(t *testing.T) {
	registry := applicationtest.Registry(t)
	script, ok := registry.Script("browser")
	if !ok {
		t.Fatal("missing generated install script")
	}
	for _, want := range []string{
		`-o "$APP_BUILD_DIR"/'remote-browser' './cmd/remote-browser'`,
		`-o "$APP_BUILD_DIR"/'browser' './cmd/browser'`,
		// The marker infra/uninstall.sh removes is the one the build writes.
		"/usr/local/lib/remote/browser.build",
		"/usr/local/bin/remote-browser chrome install",
	} {
		if !strings.Contains(string(script), want) {
			t.Errorf("install script lacks %q", want)
		}
	}
	// Remote stages the container source itself; a committed payload could
	// go stale against its source.
	if _, err := os.Stat("../infra/payload.tar.gz"); !os.IsNotExist(err) {
		t.Error("infra/payload.tar.gz is back; ship container code from backend/container/")
	}
}

func TestBrowserContainerProgramsBuild(t *testing.T) {
	registry := applicationtest.Registry(t)
	script, ok := registry.Script("browser")
	if !ok {
		t.Fatal("missing generated install script")
	}
	for _, command := range []string{"remote-browser", "browser"} {
		applicationtest.BuildContainer(t, script, command)
	}
}

func TestBrowserBackendBuildsAndDescribesRoutes(t *testing.T) {
	applicationtest.BackendRoutes(t, "browser", []string{"GET ticket"})
}

func TestBrowserScriptsRetireAndRemoveWhatTheyInstall(t *testing.T) {
	read := func(name string) string {
		raw, err := os.ReadFile("../infra/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	preinstall := read("preinstall.sh")
	for _, want := range []string{"server,http_api,websocket,screenshot,profile-preferences,cli,open-url}.mjs", "browser-up.sh", "[ -L /usr/local/bin/browser ]"} {
		if !strings.Contains(preinstall, want) {
			t.Errorf("preinstall.sh does not retire %q", want)
		}
	}
	uninstall := read("uninstall.sh")
	for _, want := range []string{"remote-browser chrome stop", "/usr/local/bin/remote-browser", "/usr/local/bin/browser", "/usr/local/lib/remote/browser.build", "rm -rf /opt/remote-browser"} {
		if !strings.Contains(uninstall, want) {
			t.Errorf("uninstall.sh does not remove %q", want)
		}
	}
	for _, line := range strings.Split(uninstall, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.Contains(line, "/workspace") {
			t.Errorf("uninstall.sh must keep the profile and its saved logins: %s", line)
		}
	}
}
