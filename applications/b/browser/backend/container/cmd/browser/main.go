// Command browser lets agents and terminals in the project drive the shared
// Chromium: list and open tabs, click, type, read text and take screenshots.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"futrx.local/catalog/applications/browser/backend/container/internal/chrome"
	"futrx.local/catalog/applications/browser/backend/container/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	env := cli.Environment{
		ServicePort: chrome.PortFromEnv("BROWSER_PORT", 8856),
		CDPPort:     chrome.PortFromEnv("BROWSER_CDP_PORT", 9222),
		ViewerID:    os.Getenv("REMOTE_BROWSER_VIEWER_ID"),
	}
	if env.ViewerID == "" {
		env.ViewerID = os.Getenv("REMOTE_BROWSER_CONTEXT")
	}
	status := cli.Run(ctx, os.Args[1:], env, os.Stdout, os.Stderr)
	stop()
	os.Exit(status)
}
