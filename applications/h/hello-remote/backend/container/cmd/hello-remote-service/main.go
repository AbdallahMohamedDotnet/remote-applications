// hello-remote-service is the supervised HTTP service inside the container.
//
//	hello-remote-service serve --port <n>   answers the greeting and health routes
//	hello-remote-service health --port <n>  probes that service, for the health check
package main

import (
	"fmt"
	"os"

	"futrx.local/catalog/applications/hello-remote/backend/container/internal/cli"
)

var version = "development"

func main() {
	if err := cli.Run(os.Args[1:], os.Getenv, os.Stdout, version); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
