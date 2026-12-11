package chrome

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeSystem records the launcher's systemctl and systemd-run calls.
type fakeSystem struct {
	calls  [][]string
	active map[string]bool
	ready  int // the readiness check passes from this attempt on; 0 never
	checks int
}

func (f *fakeSystem) run(_ context.Context, name string, args ...string) error {
	f.calls = append(f.calls, append([]string{name}, args...))
	if name == "systemctl" && args[0] == "is-active" {
		if f.active[strings.TrimSuffix(args[2], ".service")] {
			return nil
		}
		return os.ErrNotExist
	}
	if name == "systemd-run" {
		f.active["browser-chrome"] = true
	}
	return nil
}

func (f *fakeSystem) called(name string) [][]string {
	var matching [][]string
	for _, call := range f.calls {
		if call[0] == name {
			matching = append(matching, call)
		}
	}
	return matching
}

func testLauncher(t *testing.T, system *fakeSystem) (Launcher, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "chrome")
	os.WriteFile(binary, []byte("#!/bin/sh\n"), 0o755)
	var log bytes.Buffer
	return Launcher{
		StateDir:   filepath.Join(dir, "state"),
		Chrome:     binary,
		User:       "browser",
		CDPPort:    9333,
		UnitPrefix: "browser",
		Log:        &log,
		run:        system.run,
		ready: func(context.Context) bool {
			system.checks++
			return system.ready > 0 && system.checks >= system.ready
		},
		lookup: func(string) (int, int, error) { return os.Getuid(), os.Getgid(), nil },
		pause:  func(time.Duration) {},
	}, &log
}

func TestStartPreparesTheProfileAndLaunchesChromium(t *testing.T) {
	system := &fakeSystem{active: map[string]bool{}, ready: 3}
	launcher, log := testLauncher(t, system)
	profile := filepath.Join(launcher.StateDir, "profile")
	os.MkdirAll(profile, 0o755)
	os.Symlink("remote-1234", filepath.Join(profile, "SingletonLock"))

	if err := launcher.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	runs := system.called("systemd-run")
	if len(runs) != 1 || !slices.Contains(runs[0], "--unit=browser-chrome") || !slices.Contains(runs[0], "--remote-debugging-port=9333") {
		t.Fatalf("unexpected launch %v", runs)
	}
	if slices.Contains(runs[0], "--no-sandbox") {
		t.Fatal("the sandbox must stay on by default")
	}
	if _, err := os.Lstat(filepath.Join(profile, "SingletonLock")); !os.IsNotExist(err) {
		t.Fatal("a stale lock link survived while no unit owned the profile")
	}
	if info, _ := os.Stat(profile); info.Mode().Perm() != 0o700 {
		t.Fatalf("profile mode %v", info.Mode().Perm())
	}
	if got := readFile(t, filepath.Join(profile, "Default", "Preferences")); got != `{"session":{"restore_on_startup":1}}` {
		t.Fatalf("preferences %s", got)
	}
	if !strings.Contains(log.String(), "ready (cdp :9333)") {
		t.Fatalf("log %q", log.String())
	}
}

func TestStartLeavesARunningBrowserAlone(t *testing.T) {
	system := &fakeSystem{active: map[string]bool{"browser-chrome": true}, ready: 1}
	launcher, _ := testLauncher(t, system)
	profile := filepath.Join(launcher.StateDir, "profile")
	os.MkdirAll(profile, 0o755)
	os.Symlink("remote-1234", filepath.Join(profile, "SingletonLock"))

	if err := launcher.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(system.called("systemd-run")) != 0 {
		t.Fatal("a running Chromium was launched again")
	}
	if _, err := os.Lstat(filepath.Join(profile, "SingletonLock")); err != nil {
		t.Fatal("the lock link of a running Chromium was removed")
	}
}

func TestStartReportsAChromiumThatExits(t *testing.T) {
	system := &fakeSystem{active: map[string]bool{}}
	launcher, log := testLauncher(t, system)
	launcher.run = func(ctx context.Context, name string, args ...string) error {
		// Chromium never stays up.
		system.calls = append(system.calls, append([]string{name}, args...))
		if name == "systemctl" && args[0] == "is-active" {
			return os.ErrNotExist
		}
		return nil
	}
	os.MkdirAll(launcher.StateDir, 0o700)
	os.WriteFile(filepath.Join(launcher.StateDir, "browser.log"), []byte("FATAL: no usable sandbox\n"), 0o600)

	if err := launcher.Start(context.Background()); err == nil {
		t.Fatal("expected a failed start")
	}
	for _, want := range []string{"exited before CDP became ready", "FATAL: no usable sandbox", "touch " + filepath.Join(launcher.StateDir, "allow-no-sandbox")} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, log.String())
		}
	}
	last := system.calls[len(system.calls)-1]
	if !slices.Equal(last, []string{"systemctl", "stop", "browser-chrome.service", "browser-xvfb.service"}) {
		t.Fatalf("a failed start must stop its unit, last call %v", last)
	}
}

func TestStartHonoursTheNoSandboxEscapeHatch(t *testing.T) {
	system := &fakeSystem{active: map[string]bool{}, ready: 1}
	launcher, log := testLauncher(t, system)
	os.MkdirAll(launcher.StateDir, 0o700)
	os.WriteFile(filepath.Join(launcher.StateDir, "allow-no-sandbox"), nil, 0o600)
	if err := launcher.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(system.called("systemd-run")[0], "--no-sandbox") || !strings.Contains(log.String(), "WARNING: sandbox disabled") {
		t.Fatal("the escape hatch was not applied and logged")
	}
}

func TestStartRefusesAMissingChromium(t *testing.T) {
	system := &fakeSystem{active: map[string]bool{}, ready: 1}
	launcher, _ := testLauncher(t, system)
	launcher.Chrome = filepath.Join(t.TempDir(), "missing")
	if err := launcher.Start(context.Background()); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("got %v", err)
	}
}
