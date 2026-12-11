// Command remote-browser is the Browser's program inside the project
// container: the service the drawer connects to, and Chromium's installer and
// launcher.
//
//	remote-browser serve                          run the service (remote-browser.service)
//	remote-browser chrome start|stop|restart|status
//	remote-browser chrome install                 install the pinned Chrome for Testing build
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/chrome"
	"futrx.local/catalog/applications/browser/backend/container/internal/service"
)

const usage = "usage: remote-browser serve | chrome start|stop|restart|status|install"

// installDir is where the Chrome for Testing build is installed.
const installDir = "/opt/remote-browser"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	status := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(status)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 1 && args[0] == "serve":
		launcher := chrome.LauncherFromEnv(stderr)
		if err := service.New(service.ConfigFromEnv(), launcher).Run(ctx); err != nil {
			fmt.Fprintln(stderr, "remote-browser:", err)
			return 1
		}
		return 0
	case len(args) == 2 && args[0] == "chrome":
		return runChrome(ctx, args[1], stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

func runChrome(ctx context.Context, action string, stdout, stderr io.Writer) int {
	launcher := chrome.LauncherFromEnv(stdout)
	var err error
	switch action {
	case "start":
		err = launcher.Start(ctx)
	case "stop":
		err = launcher.Stop(ctx)
	case "restart":
		launcher.Stop(ctx)
		time.Sleep(time.Second)
		err = launcher.Start(ctx)
	case "status":
		if launcher.Running(ctx) {
			fmt.Fprintln(stdout, "running")
			return 0
		}
		fmt.Fprintln(stdout, "stopped")
		return 3
	case "install":
		err = install(ctx, stdout)
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, "remote-browser:", err)
		return 1
	}
	return 0
}

func install(ctx context.Context, log io.Writer) error {
	pins, err := chrome.LoadPins()
	if err != nil {
		return err
	}
	platform, err := chrome.Platform(runtime.GOARCH)
	if err != nil {
		return err
	}
	installer := chrome.Installer{Dir: installDir, Pins: pins, Platform: platform, Log: log}
	return installer.Install(ctx)
}
