// Hello Remote is the catalog's worked example. The backend root is the
// executable composition layer; hello and events remain independently owned
// importable packages within the generated host module.
package main

import (
	"futrx.local/catalog/applications/hello-remote/backend/internal/events"
	"futrx.local/catalog/applications/hello-remote/backend/internal/hello"
	"github.com/futrx-com/remote.futrx.com/pkg/applications"
	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.ServeWithRuntime(func(runtime applications.Runtime) applications.Backend {
		return hello.New(
			events.NewGreetings(runtime.Events),
			events.NewInspections(runtime.Events),
		)
	})
}
