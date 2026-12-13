//go:build linux

// Package cli dispatches the remote-terminal serve and bridge commands.
package cli

import (
	"errors"
	"flag"
	"io"
	"net"
	"os"

	"futrx.local/catalog/applications/terminal/backend/container/internal/bridge"
	"futrx.local/catalog/applications/terminal/backend/container/internal/config"
	"futrx.local/catalog/applications/terminal/backend/container/internal/server"
	"futrx.local/catalog/applications/terminal/backend/container/internal/sessions"
	"futrx.local/catalog/applications/terminal/backend/container/internal/shell"
)

const usage = "usage: remote-terminal serve|bridge [--socket <path>]"

// Run parses flags and runs the requested command.
func Run(args []string, stdin io.Reader, stdout io.Writer) error {
	return run(args, stdin, stdout, server.Listen)
}

func run(args []string, stdin io.Reader, stdout io.Writer, listen func(string) (net.Listener, error)) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	socket := flags.String("socket", config.DefaultSocket, "service socket")
	workspace := flags.String("workspace", config.WorkspaceDirectory, "directory shells start in and stay under")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "serve":
		listener, err := listen(*socket)
		if err != nil {
			return err
		}
		registry := sessions.NewRegistry(sessions.Config{
			Command:      shell.Command(*workspace, os.Getenv),
			DetachedTTL:  config.DetachedTTL,
			MaxSessions:  config.MaxSessions,
			ReplayBytes:  config.ReplayBytes,
			PollWait:     config.PollWait,
			ReapInterval: config.ReapInterval,
		})
		defer registry.Close()
		return server.Serve(listener, registry)
	case "bridge":
		return bridge.Run(stdin, stdout, *socket)
	}
	return errors.New(usage)
}
