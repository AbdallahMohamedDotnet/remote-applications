package settings

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRunRejectsInvalidCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"other"}, {"write", "extra"}, {"migrate", "extra"}} {
		err := Run(args, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("Run(%q) returned %v, want usage error", args, err)
		}
	}
}

func TestRunWriteRejectsUnreadableOrInvalidInput(t *testing.T) {
	if err := Run([]string{"write"}, iotest.ErrReader(io.ErrUnexpectedEOF), nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("stdin read error = %v", err)
	}
	if err := Run([]string{"write"}, strings.NewReader("[]"), nil); err == nil || !strings.Contains(err.Error(), "JSON object") {
		t.Fatalf("invalid settings error = %v", err)
	}
}
