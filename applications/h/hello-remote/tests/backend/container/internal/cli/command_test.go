package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionFlagPrintsTheBuildStamp(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--version"}, func(string) string { return "" }, &out, "build-7"); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "build-7\n" {
		t.Fatalf("version output = %q", got)
	}
}

func TestRejectsUnknownAndMissingCommands(t *testing.T) {
	noEnv := func(string) string { return "" }
	if err := Run(nil, noEnv, &bytes.Buffer{}, "v"); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("no command: %v", err)
	}
	if err := Run([]string{"explode"}, noEnv, &bytes.Buffer{}, "v"); err == nil || !strings.Contains(err.Error(), `unknown command "explode"`) {
		t.Fatalf("unknown command: %v", err)
	}
}

func TestCommandsRequireAValidPort(t *testing.T) {
	noEnv := func(string) string { return "" }
	for _, command := range []string{"serve", "health"} {
		for _, args := range [][]string{{command}, {command, "--port", "70000"}, {command, "--port", "x"}} {
			if err := Run(args, noEnv, &bytes.Buffer{}, "v"); err == nil {
				t.Errorf("%q accepted an invalid port", args)
			}
		}
	}
}

func TestServeNeedsItsConfiguration(t *testing.T) {
	err := Run([]string{"serve", "--port", "4780"}, func(string) string { return "" }, &bytes.Buffer{}, "v")
	if err == nil || !strings.Contains(err.Error(), "HELLO_GREETING_B64") {
		t.Fatalf("serve error = %v", err)
	}
}

func TestHealthReportsAnUnreachableService(t *testing.T) {
	// Port 1 is privileged and unused, so nothing answers there.
	if err := Run([]string{"health", "--port", "1"}, func(string) string { return "" }, &bytes.Buffer{}, "v"); err == nil {
		t.Fatal("health succeeded without a service")
	}
}
