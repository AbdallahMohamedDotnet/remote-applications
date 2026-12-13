package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) directories {
	dir := t.TempDir()
	return directories{root: filepath.Join(dir, "workspace", ".remote", "code-server"), active: filepath.Join(dir, "container", "User")}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, path, data string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0700))
	must(t, os.WriteFile(path, []byte(data), 0600))
}

func expectFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	if string(data) != want {
		t.Fatalf("%s = %q, want %q", path, data, want)
	}
}

func TestSeedOnceAndRestoreAfterContainerReplacement(t *testing.T) {
	d := fixture(t)
	must(t, d.migrate(`{"window.title":"${rootPath}"}`, "project"))
	durable := filepath.Join(d.root, "User", "settings.json")
	expectFile(t, durable, "{\n  \"window.title\": \"project\"\n}\n")
	edited := "{\n // user setting\n \"editor.fontSize\": 23,\n}\n"
	temp := filepath.Join(d.active, "settings.json.tmp")
	put(t, temp, edited)
	active := filepath.Join(d.active, "settings.json")
	must(t, os.Rename(temp, active))
	must(t, d.migrate("invalid seed", "project"))
	expectFile(t, durable, edited)
	must(t, os.RemoveAll(filepath.Dir(d.active)))
	must(t, d.migrate("{}", "other"))
	expectFile(t, active, edited)
	for path, want := range map[string]os.FileMode{d.root: 0700, filepath.Dir(durable): 0700, durable: 0600} {
		info, err := os.Stat(path)
		must(t, err)
		if info.Mode().Perm() != want {
			t.Errorf("%s permissions = %o", path, info.Mode().Perm())
		}
	}
}

func TestEditorFilesWinOverOlderCopies(t *testing.T) {
	d := fixture(t)
	edited := `{"editor.fontSize":24}`
	put(t, filepath.Join(d.active, "settings.json"), edited)
	put(t, filepath.Join(d.active, "keybindings.json"), "[]")
	put(t, filepath.Join(d.root, "User", "settings.json"), "stale")
	legacy := filepath.Join(d.root, "settings.json")
	put(t, legacy, "older")
	must(t, d.migrate("{}", ""))
	expectFile(t, filepath.Join(d.root, "User", "settings.json"), edited)
	expectFile(t, filepath.Join(d.root, "User", "keybindings.json"), "[]")
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatal("legacy copy remains")
	}
}

func TestLegacySettingsRetainComments(t *testing.T) {
	d := fixture(t)
	legacy := "{ // legacy JSONC\n \"editor.fontSize\":25\n}\n"
	put(t, filepath.Join(d.root, "settings.json"), legacy)
	must(t, d.migrate("invalid", ""))
	expectFile(t, filepath.Join(d.active, "settings.json"), legacy)
}

func TestSavePreservesDirectoryLinkAndRejectsInvalidInput(t *testing.T) {
	d := fixture(t)
	must(t, d.migrate("{}", ""))
	must(t, writeSettings(d.active, []byte(`{"editor.fontSize":26,"window.title":"${rootPath}"}`), "project"))
	for _, raw := range []string{"[]", "null", "invalid"} {
		if writeSettings(d.active, []byte(raw), "") == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	link, err := os.Readlink(d.active)
	must(t, err)
	if link != filepath.Join(d.root, "User") {
		t.Fatal("lost User link")
	}
	must(t, d.migrate("{}", ""))
	expectFile(t, filepath.Join(link, "settings.json"), "{\n  \"editor.fontSize\": 26,\n  \"window.title\": \"project\"\n}\n")
}

func TestWriteSettingsPreservesBlockingFile(t *testing.T) {
	d := fixture(t)
	put(t, d.active, "existing file")
	if err := writeSettings(d.active, []byte("{}"), "demo"); err == nil {
		t.Fatal("write succeeded despite a blocked User directory")
	}
	expectFile(t, d.active, "existing file")
}

func TestFailedAtomicReplaceRemovesTemporaryFile(t *testing.T) {
	d := fixture(t)
	path := filepath.Join(d.active, "settings.json", "existing")
	put(t, path, "preserve me")
	if err := writeSettings(d.active, []byte("{}"), "demo"); err == nil {
		t.Fatal("replaced a nonempty directory with settings")
	}
	expectFile(t, path, "preserve me")
	entries, err := os.ReadDir(d.active)
	must(t, err)
	if len(entries) != 1 {
		t.Fatalf("temporary settings file left behind: %v", entries)
	}
}
