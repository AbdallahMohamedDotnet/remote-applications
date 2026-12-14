package containerinfo

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRunPrintsTheBuildStamp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := Run([]string{"--version"}, "build-7", &stdout, &stderr); status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr.String())
	}
	if stdout.String() != "build-7\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunRejectsArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := Run([]string{"extra"}, "build-7", &stdout, &stderr); status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stdout.Len() != 0 || stderr.String() != "usage: hello-remote-info [--version]\n" {
		t.Fatalf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
}

func TestRunPrintsTheContainerFactsAsJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := Run(nil, "build-7", &stdout, &stderr); status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr.String())
	}
	var info Info
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
		t.Fatalf("stdout %q is not JSON: %v", stdout.String(), err)
	}
	if info.Hostname == "" || info.CPUCount < 1 {
		t.Fatalf("info = %+v", info)
	}
}
