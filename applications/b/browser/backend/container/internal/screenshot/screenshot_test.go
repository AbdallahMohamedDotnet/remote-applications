package screenshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveWritesAPrivateFileOnce(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	file, err := Save([]byte("png"), "page.png")
	if err != nil {
		t.Fatal(err)
	}
	if file != filepath.Join(Dir(), "page.png") {
		t.Fatalf("saved to %s", file)
	}
	info, _ := os.Stat(file)
	dir, _ := os.Stat(Dir())
	if info.Mode().Perm() != 0o600 || dir.Mode().Perm() != 0o700 {
		t.Fatalf("file %v, directory %v", info.Mode().Perm(), dir.Mode().Perm())
	}
	if _, err := Save([]byte("other"), "page.png"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("an existing capture was replaced: %v", err)
	}
	generated, err := Save([]byte("png"), "")
	if err != nil || !strings.HasPrefix(filepath.Base(generated), "browser-") || !strings.HasSuffix(generated, ".png") {
		t.Fatalf("generated %q %v", generated, err)
	}
}

func TestSaveKeepsCapturesInsideItsDirectory(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	file, err := Save([]byte("png"), "../../escape.png")
	if err != nil || filepath.Dir(file) != Dir() {
		t.Fatalf("saved to %s, %v", file, err)
	}
	if _, err := Save([]byte("png"), "notes.txt"); err == nil || err.Error() != "Use a .png filename." {
		t.Fatalf("got %v", err)
	}
}

func TestSaveRefusesASharedDirectory(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	if err := os.Mkdir(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Save([]byte("png"), "page.png"); err == nil || !strings.Contains(err.Error(), "must be private") {
		t.Fatalf("got %v", err)
	}
}
