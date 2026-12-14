package main

import (
	"fmt"
	"os"

	"futrx.local/catalog/applications/hello-remote/backend/container/internal/greeting"
)

var version = "development"

func main() {
	if err := greeting.Run(os.Args[1:], version, os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
