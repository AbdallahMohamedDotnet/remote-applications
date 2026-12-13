package settings

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFailedSeedCanBeRetried(t *testing.T) {
	d := fixture(t)
	if err := d.migrate("invalid", "demo"); err == nil {
		t.Fatal("accepted invalid seed")
	}
	if _, err := os.Lstat(d.active); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed install exposed the User link: %v", err)
	}
	must(t, d.migrate("{}", "demo"))
	expectFile(t, filepath.Join(d.active, "settings.json"), "{}\n")
}

func TestMigrationPreservesFilesBlockingRequiredDirectories(t *testing.T) {
	for _, location := range []string{"persistent", "active"} {
		t.Run(location, func(t *testing.T) {
			d := fixture(t)
			path := d.root
			if location == "active" {
				path = filepath.Dir(d.active)
			}
			put(t, path, "existing file")
			if err := d.migrate("{}", "demo"); err == nil {
				t.Fatal("migration succeeded despite a blocked directory")
			}
			expectFile(t, path, "existing file")
		})
	}
}

func TestMigrationPreservesBrokenUserLink(t *testing.T) {
	d := fixture(t)
	must(t, os.MkdirAll(filepath.Dir(d.active), 0700))
	must(t, os.Symlink("missing", d.active))
	if err := d.migrate("{}", "demo"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("broken link returned %v", err)
	}
	if dest, err := os.Readlink(d.active); err != nil || dest != "missing" {
		t.Fatalf("original link changed: %q, %v", dest, err)
	}
}

func TestMigrationLeavesEditorAndBackupIntactOnCopyFailure(t *testing.T) {
	d := fixture(t)
	active := filepath.Join(d.active, "settings.json")
	legacy := filepath.Join(d.root, "settings.json")
	put(t, active, "editor changes")
	put(t, legacy, "previous backup")
	t.Setenv("PATH", t.TempDir()) // Make cp unavailable.
	if err := d.migrate("{}", "demo"); !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("copy failure returned %v", err)
	}
	expectFile(t, active, "editor changes")
	expectFile(t, legacy, "previous backup")
}

func TestReplaceDirectoryRestoresUserOnLinkFailure(t *testing.T) {
	d := fixture(t)
	path := filepath.Join(d.active, "keybindings.json")
	put(t, path, "custom bindings")
	// An empty target makes symlink creation fail after the original is moved.
	if err := replaceDirectory(d.active, "", true); err == nil {
		t.Fatal("accepted empty link target")
	}
	expectFile(t, path, "custom bindings")
	expectNoBackups(t, d.active)
}

func TestReplaceDirectoryCleansUpIfUserDisappears(t *testing.T) {
	d := fixture(t)
	must(t, os.MkdirAll(filepath.Dir(d.active), 0700))
	if err := replaceDirectory(d.active, d.root, true); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing source returned %v", err)
	}
	expectNoBackups(t, d.active)
}

func expectNoBackups(t *testing.T, active string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(active), ".User-migration-*"))
	must(t, err)
	if len(matches) > 0 {
		t.Fatalf("migration left temporary backups: %v", matches)
	}
}
