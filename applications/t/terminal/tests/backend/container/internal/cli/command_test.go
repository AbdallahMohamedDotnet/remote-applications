//go:build linux

package cli

import (
	"errors"
	"io"
	"net"
	"path/filepath"
	"testing"
	"testing/iotest"
)

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"invalid"}, {"bridge", "extra"}, {"serve", "--socket"}} {
		if err := Run(args, nil, io.Discard); err == nil || err.Error() != usage {
			t.Errorf("%q: %v", args, err)
		}
	}
}

func TestBridgeReturnsInputFailure(t *testing.T) {
	err := Run([]string{"bridge", "--socket", filepath.Join(t.TempDir(), "service")}, iotest.ErrReader(io.ErrUnexpectedEOF), io.Discard)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("bridge: %v", err)
	}
}

func TestServeReturnsListenerFailures(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "service")
	args := []string{"serve", "--socket", socket, "--workspace", t.TempDir()}
	denied := errors.New("access denied")
	err := run(args, nil, io.Discard, func(path string) (net.Listener, error) {
		if path != socket {
			t.Fatalf("unexpected socket %q", path)
		}
		return nil, denied
	})
	if !errors.Is(err, denied) {
		t.Fatalf("opening socket: %v", err)
	}

	// A closed listener lets the real server unwind without leaving a background service.
	err = run(args, nil, io.Discard, func(path string) (net.Listener, error) {
		listener, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		if err := listener.Close(); err != nil {
			t.Fatal(err)
		}
		return listener, nil
	})
	if !errors.Is(err, net.ErrClosed) {
		t.Fatalf("accepting connections: %v", err)
	}
}
