// Package cli dispatches the hello-remote-service serve and health commands.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"futrx.local/catalog/applications/hello-remote/backend/container/internal/service"
)

// Run parses the command line and runs the requested command. version is the
// build stamp Remote injects into the executable.
func Run(args []string, getenv func(string) string, stdout io.Writer, version string) error {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, version)
		return nil
	}
	if len(args) == 0 {
		return errors.New("usage: hello-remote-service serve|health [options]")
	}

	switch args[0] {
	case "serve":
		port, err := parsePort("serve", "TCP port to listen on", args[1:])
		if err != nil {
			return err
		}
		return service.Serve(port, getenv, version)
	case "health":
		port, err := parsePort("health", "TCP port to probe", args[1:])
		if err != nil {
			return err
		}
		return service.Health(port)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func parsePort(command, description string, args []string) (int, error) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", 0, description)
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if *port < 1 || *port > 65535 {
		return 0, fmt.Errorf("port must be between 1 and 65535")
	}
	return *port, nil
}
