package main

import (
	"fmt"
	"os"

	"futrx.local/catalog/applications/code-server/backend/container/internal/settings"
)

func main() {
	if err := settings.Run(os.Args[1:], os.Stdin, os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
