// Hello Remote is the catalog's worked example. The backend root is the
// executable composition layer; hello and events remain independently owned
// internal packages within the generated host module.
package main

import (
	appEvents "futrx.local/catalog/applications/hello-remote/backend/internal/events"
	appHello "futrx.local/catalog/applications/hello-remote/backend/internal/hello"
	"github.com/futrx-com/remote.futrx.com/pkg/applications"
	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.ServeWithRuntime(func(runtime applications.Runtime) applications.Backend {
		return appHello.New(
			appEvents.NewGreetings(runtime.Events),
			appEvents.NewInspections(runtime.Events),
		)
	})
}
