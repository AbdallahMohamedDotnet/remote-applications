//go:build linux

// Terminal's host backend. The project's shells run in the container's
// remote-terminal service; this backend relays the drawer's requests to it
// through one `lxc exec … remote-terminal bridge` process per installation.
package main

import (
	"futrx.local/catalog/applications/terminal/backend/internal/containerio"
	"futrx.local/catalog/applications/terminal/backend/internal/terminal"

	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.Serve(terminal.New(func(container string) terminal.Relay {
		bridge := containerio.NewBridge(containerio.BridgeCommand(container))
		go bridge.Warm()
		return bridge
	}))
}
