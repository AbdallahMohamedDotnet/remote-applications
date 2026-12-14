package main

import (
	"os"

	"futrx.local/catalog/applications/hello-remote/backend/container/internal/containerinfo"
)

var version = "development"

// REQUIRED — each cmd/<name> program needs package main and func main().
// Remote supplies packaging, the Go toolchain, installation, and build markers.
func main() {
	os.Exit(containerinfo.Run(os.Args[1:], version, os.Stdout, os.Stderr))
}
