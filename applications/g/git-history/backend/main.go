// Git History's host backend exposes repository routes through a fixed
// program executed in the project container.
package main

import (
	"futrx.local/catalog/applications/git-history/backend/internal/containerio"
	"futrx.local/catalog/applications/git-history/backend/internal/history"

	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.Serve(history.New(containerio.Run))
}
