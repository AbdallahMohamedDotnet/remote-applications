package main

import (
	"futrx.local/catalog/applications/code-server/backend/internal/containerio"
	"futrx.local/catalog/applications/code-server/backend/internal/settings"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.ServeWithRuntime(func(_ applications.Runtime) applications.Backend {
		store := settings.NewStore(containerio.ReadSettings, containerio.WriteSettings)
		return settings.New(store)
	})
}
