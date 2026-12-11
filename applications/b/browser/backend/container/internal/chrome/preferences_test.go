package chrome

import (
	"os"
	"path/filepath"
	"testing"
)

func preferencesFile(t *testing.T, contents *string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "Preferences")
	if contents != nil {
		if err := os.WriteFile(file, []byte(*contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return file
}

func readFile(t *testing.T, file string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func ptr(value string) *string { return &value }

func TestSessionRestoreIsCreatedWhenPreferencesAreAbsent(t *testing.T) {
	file := preferencesFile(t, nil)
	if err := EnableSessionRestore(file); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, file); got != `{"session":{"restore_on_startup":1}}` {
		t.Fatalf("got %s", got)
	}
}

func TestSessionRestoreKeepsOtherPreferencesAndExactNumbers(t *testing.T) {
	file := preferencesFile(t, ptr(`{"account":{"signedIn":true},"big":13385012345678901234,"session":{"restore_on_startup":0,"startup_urls":["https://example.test"]}}`))
	cookies := filepath.Join(filepath.Dir(file), "Cookies")
	os.WriteFile(cookies, []byte("persistent cookie data"), 0o600)

	if err := EnableSessionRestore(file); err != nil {
		t.Fatal(err)
	}
	want := `{"account":{"signedIn":true},"big":13385012345678901234,"session":{"restore_on_startup":1,"startup_urls":["https://example.test"]}}`
	if got := readFile(t, file); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if readFile(t, cookies) != "persistent cookie data" {
		t.Fatal("cookies changed")
	}
}

func TestSessionRestoreNormalizesInvalidContainers(t *testing.T) {
	for _, contents := range []string{`{"session":[]}`, `[]`, `"text"`} {
		file := preferencesFile(t, ptr(contents))
		if err := EnableSessionRestore(file); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, file); got != `{"session":{"restore_on_startup":1}}` {
			t.Fatalf("%s became %s", contents, got)
		}
	}
}

func TestSessionRestoreLeavesMalformedPreferencesAlone(t *testing.T) {
	for _, malformed := range []string{`{"session":`, `{} {}`} {
		file := preferencesFile(t, ptr(malformed))
		if err := EnableSessionRestore(file); err == nil {
			t.Fatalf("%q: expected an error", malformed)
		}
		if readFile(t, file) != malformed {
			t.Fatalf("%q was changed", malformed)
		}
	}
}
