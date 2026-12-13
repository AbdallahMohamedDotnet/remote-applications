package tasks

import (
	"os"
	"reflect"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

func TestLoadRestoresCommittedSnapshotAfterRestart(t *testing.T) {
	instance := applications.Instance{DataDir: t.TempDir()}
	var original, restarted taskStore
	if err := original.load(instance); err != nil {
		t.Fatal(err)
	}
	want := map[string]Task{"job": {ID: "job", Name: "Weekly", Enabled: true, NextRunAt: 123, RunCount: 2}}
	if err := original.commit(want); err != nil {
		t.Fatal(err)
	}
	if err := restarted.load(instance); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restarted.tasks, want) {
		t.Fatalf("restored tasks: %+v", restarted.tasks)
	}
}

func TestLoadDistinguishesNullAndCorruptSnapshots(t *testing.T) {
	var store taskStore
	instance := applications.Instance{DataDir: t.TempDir()}
	store.instance = instance
	if err := os.WriteFile(store.filename(), []byte("null"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.load(instance); err != nil || store.tasks == nil || len(store.tasks) != 0 {
		t.Fatalf("load null: %v, %#v", err, store.tasks)
	}
	if err := os.WriteFile(store.filename(), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.load(instance); err == nil {
		t.Fatal("accepted corrupt snapshot")
	}
}
