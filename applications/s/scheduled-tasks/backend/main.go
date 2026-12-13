package main

import (
	"futrx.local/catalog/applications/scheduled-tasks/backend/internal/tasks"
	"github.com/futrx-com/remote.futrx.com/pkg/applications"
	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	rpc.ServeWithRuntime(func(runtime applications.Runtime) applications.Backend {
		return tasks.New(tasks.NewPublisher(runtime.Events), runtime.AgentTurns)
	})
}
