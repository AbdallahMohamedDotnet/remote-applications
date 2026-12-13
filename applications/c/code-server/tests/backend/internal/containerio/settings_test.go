package containerio

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use a private PATH so a failed fixture can never invoke a real container.
func fakeLXC(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lxc"), []byte("#!/bin/sh\nset -eu\n"+body), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestReadSettingsReturnsActiveFileVerbatim(t *testing.T) {
	fakeLXC(t, `
[ "$#" = 5 ]
[ "$*" = "exec project-demo -- cat /root/.local/share/code-server/User/settings.json" ]
printf '{"editor.fontSize": 17}\n'
`)
	got, err := ReadSettings("project-demo")
	if err != nil || string(got) != "{\"editor.fontSize\": 17}\n" {
		t.Fatalf("read returned %q, %v", got, err)
	}
}

func TestWriteSettingsSendsContentOnlyOnStdin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stdin")
	t.Setenv("RECORD", path)
	fakeLXC(t, `
[ "$#" = 5 ]
[ "$*" = "exec project-demo -- /usr/local/bin/code-server-settings write" ]
/bin/cat > "$RECORD"
`)
	content := "{\n  \"window.title\": \"$HOME and spaces\"\n}\n"
	if err := WriteSettings("project-demo", []byte(content)); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != content {
		t.Fatalf("recorded stdin = %q, %v", data, err)
	}
}

func TestSettingsCommandsPreserveExitErrors(t *testing.T) {
	fakeLXC(t, "echo 'container offline' >&2\nexit 3\n")
	var exit *exec.ExitError
	data, err := ReadSettings("project-demo")
	if data != nil || !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("failed read returned %q, %v", data, err)
	}
	err = WriteSettings("project-demo", []byte("{}"))
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || !strings.HasSuffix(err.Error(), ": container offline") {
		t.Fatalf("write lost the command failure: %v", err)
	}
}
