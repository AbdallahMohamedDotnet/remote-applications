package main

import (
	"futrx.local/catalog/applications/hello-permissions/backend/internal/greetings"
	"github.com/futrx-com/remote.futrx.com/pkg/applications"
	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.ServeWithRuntime(func(runtime applications.Runtime) applications.Backend {
		return greetings.New(greetings.NewPublisher(runtime.Events))
	})
}
