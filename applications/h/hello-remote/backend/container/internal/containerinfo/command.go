package containerinfo

import (
	"encoding/json"
	"fmt"
	"io"
)

// Run is the hello-remote-info command. It prints the container facts as JSON
// and returns the process exit status: 0 on success, 1 when inspection or
// encoding fails and 2 for a usage error. version is Remote's build stamp.
func Run(args []string, version string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: hello-remote-info [--version]")
		return 2
	}
	info, err := Read()
	if err != nil {
		fmt.Fprintf(stderr, "inspect container: %v\n", err)
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(info); err != nil {
		fmt.Fprintf(stderr, "encode container info: %v\n", err)
		return 1
	}
	return 0
}
