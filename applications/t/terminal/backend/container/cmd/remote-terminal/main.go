//go:build linux

// remote-terminal keeps the project's shells inside its container.
//
//	remote-terminal serve   runs as remote-terminal.service and owns every
//	                        shell, answering on a root-only Unix socket
//	remote-terminal bridge  relays Terminal's host backend requests from stdin
//	                        to that socket; the host runs it through `lxc exec`
//
// Nothing listens on a TCP port. Shells belong to the service, so they outlive
// the bridge, the host backend and Remote itself restarting.
package main

import (
	"fmt"
	"os"

	"futrx.local/catalog/applications/terminal/backend/container/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
