package cli

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestParseReadsGlobalFlagsAnywhere(t *testing.T) {
	c, err := parse([]string{"click", "--tab", "T1", "--text", "Save", "--viewer", "V1"}, Environment{ViewerID: "env"})
	if err != nil {
		t.Fatal(err)
	}
	if c.tabID != "T1" || c.viewerID != "V1" || c.name != "click" || strings.Join(c.rest, " ") != "--text Save" {
		t.Fatalf("parsed %+v", c)
	}
}

func TestParseViewerPrecedence(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"tabs", "--context", "legacy"}, "legacy"},
		{[]string{"tabs", "--context", "legacy", "--viewer", "new"}, "new"},
		{[]string{"tabs"}, "from-env"},
	} {
		c, err := parse(tc.args, Environment{ViewerID: "from-env"})
		if err != nil || c.viewerID != tc.want {
			t.Errorf("%v: viewer %q %v", tc.args, c.viewerID, err)
		}
	}
	if _, err := parse([]string{"tabs", "--tab", "--viewer", "x"}, Environment{}); err == nil || err.Error() != "Provide an ID after --tab." {
		t.Fatalf("got %v", err)
	}
}

func TestParseCaptureAndBareAddresses(t *testing.T) {
	c, _ := parse([]string{"--screenshot", "click", "10", "20"}, Environment{})
	if !c.capture || c.name != "click" {
		t.Fatalf("parsed %+v", c)
	}
	c, _ = parse([]string{"https://example.test/login"}, Environment{})
	if c.name != "open" || first(c.rest) != "https://example.test/login" {
		t.Fatalf("a bare address must open it, parsed %+v", c)
	}
	c, _ = parse([]string{"example.test"}, Environment{})
	if c.name != "example.test" {
		t.Fatalf("only web addresses open, parsed %+v", c)
	}
}

func TestParseLocator(t *testing.T) {
	if where, _ := parseLocator([]string{"--text", "Sign in"}); where.text != "Sign in" {
		t.Fatalf("%+v", where)
	}
	if where, _ := parseLocator([]string{"--selector", "#save"}); where.selector != "#save" {
		t.Fatalf("%+v", where)
	}
	if where, _ := parseLocator([]string{"12.5", "40"}); where.at == nil || where.at.X != 12.5 || where.at.Y != 40 {
		t.Fatalf("%+v", where)
	}
	if _, err := parseLocator([]string{"left"}); err == nil || err.Error() != "Give X Y, --text or --selector." {
		t.Fatalf("got %v", err)
	}
}

func TestScriptsQuoteCommandLineValues(t *testing.T) {
	script := locateScript(locator{text: `x"); alert("pwned`}, true)
	if !strings.Contains(script, `const text = "x\"); alert(\"pwned";`) || !strings.Contains(script, "const selector = null;") || !strings.Contains(script, "const fill = true;") {
		t.Fatalf("unsafe or wrong script:\n%s", script)
	}
	if !strings.Contains(setDateScript(`2024-01-02`), `const value = "2024-01-02";`) {
		t.Fatal("date value missing")
	}
	if !strings.Contains(focusedFieldScript(point{X: 1.5, Y: 2}), "elementFromPoint(1.5, 2)") {
		t.Fatal("coordinates missing")
	}
}

// fakeService is the Browser service's loopback API.
func fakeService(t *testing.T, handler http.HandlerFunc) Environment {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	port, _ := strconv.Atoi(server.URL[strings.LastIndex(server.URL, ":")+1:])
	return Environment{ServicePort: port, CDPPort: 1}
}

func TestTabsAndOpenUseTheService(t *testing.T) {
	var seen []string
	env := fakeService(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.String())
		if r.URL.Path == "/api/tabs" {
			w.Write([]byte(`[{"id":"T1","title":"","url":"about:blank"},{"id":"T2","title":"Two","url":"https://two.test/"}]`))
			return
		}
		body := new(bytes.Buffer)
		body.ReadFrom(r.Body)
		if body.String() != `{"action":"new","value":"https://example.test/"}` {
			t.Errorf("open sent %s", body)
		}
		w.Write([]byte(`{"id":"T3"}`))
	})
	var out, errs bytes.Buffer
	if status := Run(context.Background(), []string{"--viewer", "V", "tabs"}, env, &out, &errs); status != 0 {
		t.Fatalf("tabs failed: %s", errs.String())
	}
	if out.String() != "T1  (untitled)  about:blank\nT2  Two  https://two.test/\n" {
		t.Fatalf("tabs printed %q", out.String())
	}
	out.Reset()
	if status := Run(context.Background(), []string{"https://example.test/"}, env, &out, &errs); status != 0 || out.String() != "T3\n" {
		t.Fatalf("open: %d %q %q", status, out.String(), errs.String())
	}
	if seen[0] != "GET /api/tabs?context=V&viewerId=V" {
		t.Fatalf("tabs request %q", seen[0])
	}
}

func TestServiceErrorsReachTheCaller(t *testing.T) {
	env := fakeService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"Open the Browser drawer before using the Browser CLI."}`))
	})
	var out, errs bytes.Buffer
	if status := Run(context.Background(), []string{"text"}, env, &out, &errs); status != 1 {
		t.Fatalf("status %d", status)
	}
	if errs.String() != "Open the Browser drawer before using the Browser CLI.\n" {
		t.Fatalf("stderr %q", errs.String())
	}
	if status := Run(context.Background(), []string{"tabs"}, Environment{ServicePort: 1}, &out, &errs); status != 1 ||
		!strings.Contains(errs.String(), "Browser service is offline.") {
		t.Fatalf("offline: %d %q", status, errs.String())
	}
}

func TestHelpPrintsUsage(t *testing.T) {
	var out, errs bytes.Buffer
	if status := Run(context.Background(), nil, Environment{}, &out, &errs); status != 0 || !strings.HasPrefix(out.String(), "Usage: browser") {
		t.Fatalf("%d %q", status, out.String())
	}
}
