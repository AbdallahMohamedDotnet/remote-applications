package chrome

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/devtools"
)

const (
	readyAttempts = 30
	logTailLines  = 15
)

// Launcher runs headless Chromium as the unprivileged browser user in a
// supervised transient systemd unit, with DevTools on loopback. It runs as
// root inside the project container.
type Launcher struct {
	// StateDir holds the profile and Chromium's log. It is in the workspace,
	// so it survives container replacement.
	StateDir   string
	Chrome     string
	User       string
	CDPPort    int
	UnitPrefix string
	Log        io.Writer

	// Seams for tests; nil means the real system.
	run    func(ctx context.Context, name string, args ...string) error
	ready  func(ctx context.Context) bool
	lookup func(name string) (uid, gid int, err error)
	pause  func(time.Duration)
}

// LauncherFromEnv is the production launcher. Every path, port and unit name
// can be overridden, so a second instance can run beside a live one.
func LauncherFromEnv(log io.Writer) Launcher {
	return Launcher{
		StateDir:   envOr("BROWSER_STATE_DIR", "/workspace/.browser"),
		Chrome:     envOr("BROWSER_CHROME", "/opt/remote-browser/chrome/chrome"),
		User:       envOr("BROWSER_USER_NAME", "browser"),
		CDPPort:    PortFromEnv("BROWSER_CDP_PORT", 9222),
		UnitPrefix: envOr("BROWSER_UNIT_PREFIX", "browser"),
		Log:        log,
	}
}

// PortFromEnv reads a port, falling back when it is unset or invalid.
func PortFromEnv(key string, fallback int) int {
	port, err := strconv.Atoi(os.Getenv(key))
	if err != nil || port <= 0 || port > 65535 {
		return fallback
	}
	return port
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (l Launcher) profile() string    { return filepath.Join(l.StateDir, "profile") }
func (l Launcher) logFile() string    { return filepath.Join(l.StateDir, "browser.log") }
func (l Launcher) chromeUnit() string { return l.UnitPrefix + "-chrome" }

// legacyUnit is the Xvfb display headed Chromium used before it went headless.
func (l Launcher) legacyUnit() string { return l.UnitPrefix + "-xvfb" }

// noSandboxFlag is the opt-in escape hatch for hosts where Chromium's sandbox
// cannot start (for example, unprivileged user namespaces are disabled).
func (l Launcher) noSandboxFlag() string { return filepath.Join(l.StateDir, "allow-no-sandbox") }

// Start launches Chromium unless it is already running, and waits until its
// DevTools endpoint answers.
func (l Launcher) Start(ctx context.Context) error {
	if info, err := os.Stat(l.Chrome); err != nil || info.Mode()&0o111 == 0 {
		l.logf("Chromium is not installed at %s; reinstall the Browser application", l.Chrome)
		return fmt.Errorf("Chromium is not installed at %s", l.Chrome)
	}
	// Installations from before the headless browser may still run it. Restart
	// once so the current launch arguments take effect.
	if l.unitActive(ctx, l.legacyUnit()) {
		if err := l.systemctl(ctx, "stop", l.chromeUnit()+".service", l.legacyUnit()+".service"); err != nil {
			return err
		}
	}
	if err := l.prepareState(ctx); err != nil {
		return err
	}
	if err := l.startChrome(ctx); err != nil {
		return err
	}
	for attempt := 0; attempt < readyAttempts; attempt++ {
		if l.isReady(ctx) {
			l.logf("ready (cdp :%d)", l.CDPPort)
			return nil
		}
		if !l.unitActive(ctx, l.chromeUnit()) {
			l.logf("Chromium exited before CDP became ready; last log lines:")
			l.logTail()
			if _, err := os.Stat(l.noSandboxFlag()); err != nil {
				l.logf("if the sandbox cannot start on this host, run: touch %s", l.noSandboxFlag())
			}
			l.Stop(ctx)
			return errors.New("Chromium exited before its DevTools endpoint was ready")
		}
		l.sleep(time.Second)
	}
	l.logf("timed out waiting for CDP")
	l.Stop(ctx)
	return errors.New("timed out waiting for Chromium's DevTools endpoint")
}

// Stop stops Chromium. Stopping what is not running is not an error.
func (l Launcher) Stop(ctx context.Context) error {
	_ = l.systemctl(ctx, "stop", l.chromeUnit()+".service", l.legacyUnit()+".service")
	return nil
}

// Running reports whether Chromium's unit is active and DevTools answers.
func (l Launcher) Running(ctx context.Context) bool {
	return l.unitActive(ctx, l.chromeUnit()) && l.isReady(ctx)
}

// prepareState creates the profile and hands it to the browser user. Remote
// re-owns the whole workspace to container root whenever the project
// container launches, which would lock Chromium out of its own profile.
func (l Launcher) prepareState(ctx context.Context) error {
	uid, gid, err := l.lookupUser()
	if err != nil {
		return err
	}
	for _, dir := range []string{l.StateDir, l.profile()} {
		if err := ownedDir(dir, uid, gid); err != nil {
			return err
		}
	}
	logFile, err := os.OpenFile(l.logFile(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	logFile.Close()
	// Hand back only what changed. WalkDir never follows symlinks, and Lchown
	// never dereferences them.
	err = filepath.WalkDir(l.StateDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok && int(stat.Uid) != uid {
			return os.Lchown(path, uid, gid)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// A force-deleted container cannot let Chromium clean its lock links.
	// Remove only those, and only while no unit owns the profile.
	if !l.unitActive(ctx, l.chromeUnit()) {
		for _, lock := range []string{"SingletonLock", "SingletonCookie", "SingletonSocket"} {
			path := filepath.Join(l.profile(), lock)
			if info, err := os.Lstat(path); err == nil && info.Mode()&fs.ModeSymlink != 0 {
				os.Remove(path)
			}
		}
	}
	defaults := filepath.Join(l.profile(), "Default")
	if err := ownedDir(defaults, uid, gid); err != nil {
		return err
	}
	preferences := filepath.Join(defaults, "Preferences")
	if err := EnableSessionRestore(preferences); err != nil {
		return fmt.Errorf("enable session restore: %w", err)
	}
	return os.Chown(preferences, uid, gid)
}

// Arguments are the systemd-run arguments that start Chromium.
func (l Launcher) Arguments(sandbox bool) []string {
	args := []string{
		"--quiet", "--collect", "--unit=" + l.chromeUnit(), "--service-type=exec",
		"--uid=" + l.User, "--setenv=HOME=" + l.StateDir,
		// TasksMax counts threads: Chromium passes the 300-task systemd default
		// with a few tabs, and its zygote cannot launch renderers again after
		// one failure.
		"-p", "MemoryMax=1536M", "-p", "CPUQuota=200%", "-p", "TasksMax=1200",
		"-p", "StandardOutput=append:" + l.logFile(), "-p", "StandardError=append:" + l.logFile(),
		l.Chrome,
		"--user-data-dir=" + l.profile(),
	}
	if !sandbox {
		args = append(args, "--no-sandbox")
	}
	// The drawer sets the viewed tab's size through DevTools. Keep the default
	// surface small for tabs without a viewer.
	return append(args,
		"--headless", "--no-first-run", "--no-default-browser-check",
		"--disable-dev-shm-usage",
		"--use-gl=angle", "--use-angle=swiftshader-webgl",
		"--renderer-process-limit=4",
		"--disable-background-networking",
		"--disable-features=Translate,MediaRouter,OptimizationHints",
		"--metrics-recording-only",
		"--mute-audio",
		"--remote-debugging-port="+strconv.Itoa(l.CDPPort),
		"--force-device-scale-factor=2",
		"--window-position=0,0", "--window-size=400,300",
	)
}

func (l Launcher) startChrome(ctx context.Context) error {
	if l.unitActive(ctx, l.chromeUnit()) {
		return nil
	}
	sandbox := true
	if _, err := os.Stat(l.noSandboxFlag()); err == nil {
		sandbox = false
		l.logf("WARNING: sandbox disabled by %s", l.noSandboxFlag())
	}
	_ = l.systemctl(ctx, "reset-failed", l.chromeUnit()+".service")
	return l.command(ctx, "systemd-run", l.Arguments(sandbox)...)
}

func (l Launcher) unitActive(ctx context.Context, unit string) bool {
	return l.systemctl(ctx, "is-active", "--quiet", unit+".service") == nil
}

func (l Launcher) systemctl(ctx context.Context, args ...string) error {
	return l.command(ctx, "systemctl", args...)
}

func (l Launcher) command(ctx context.Context, name string, args ...string) error {
	if l.run != nil {
		return l.run(ctx, name, args...)
	}
	output, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil && len(output) > 0 && name != "systemctl" {
		return fmt.Errorf("%s: %w: %s", name, err, bytesTrim(output))
	}
	return err
}

func (l Launcher) isReady(ctx context.Context) bool {
	if l.ready != nil {
		return l.ready(ctx)
	}
	return devtools.NewEndpoint(l.CDPPort).Ready(ctx)
}

func (l Launcher) lookupUser() (int, int, error) {
	if l.lookup != nil {
		return l.lookup(l.User)
	}
	account, err := user.Lookup(l.User)
	if err != nil {
		return 0, 0, fmt.Errorf("look up the %s user: %w", l.User, err)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return 0, 0, err
	}
	gid, err := strconv.Atoi(account.Gid)
	return uid, gid, err
}

func (l Launcher) sleep(d time.Duration) {
	if l.pause != nil {
		l.pause(d)
		return
	}
	time.Sleep(d)
}

func (l Launcher) logf(format string, args ...any) {
	if l.Log != nil {
		fmt.Fprintf(l.Log, "[remote-browser] "+format+"\n", args...)
	}
}

func (l Launcher) logTail() {
	file, err := os.Open(l.logFile())
	if err != nil || l.Log == nil {
		return
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > logTailLines {
			lines = lines[1:]
		}
	}
	for _, line := range lines {
		fmt.Fprintln(l.Log, line)
	}
}

// ownedDir creates dir if needed and gives it to uid:gid with mode 0700.
func ownedDir(dir string, uid, gid int) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chown(dir, uid, gid); err != nil {
		return err
	}
	return os.Chmod(dir, 0o700)
}

func bytesTrim(output []byte) string {
	const limit = 2000
	if len(output) > limit {
		output = output[len(output)-limit:]
	}
	return string(output)
}
