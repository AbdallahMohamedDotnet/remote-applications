package chrome

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedPinsCoverBothPlatforms(t *testing.T) {
	pins, err := LoadPins()
	if err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		platform, err := Platform(arch)
		if err != nil || pins.SHA256[platform] == "" {
			t.Fatalf("%s: platform %q, digest %q, %v", arch, platform, pins.SHA256[platform], err)
		}
	}
	if _, err := Platform("riscv64"); err == nil {
		t.Fatal("riscv64 is not a Chrome for Testing platform")
	}
}

// fakeArchive is a Chrome for Testing zip whose chrome binary reports version.
func fakeArchive(t *testing.T, version string, extra func(*zip.Writer)) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	add := func(name string, mode fs.FileMode, body string) {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(mode)
		w, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	add("chrome-linux64/", fs.ModeDir|0o755, "")
	add("chrome-linux64/chrome", 0o700, "#!/bin/sh\necho 'Google Chrome for Testing "+version+"'\n")
	add("chrome-linux64/resources.pak", 0o600, "data")
	if extra != nil {
		extra(writer)
	}
	writer.Close()
	return buffer.Bytes()
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func serveArchive(t *testing.T, status int, archive []byte) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write(archive)
	}))
	t.Cleanup(server.Close)
	return server.URL + "/chrome-linux64.zip"
}

func testInstaller(t *testing.T, archive []byte, sources ...string) Installer {
	return Installer{
		Dir:      t.TempDir(),
		Pins:     Pins{Version: "1.2.3.4", SHA256: map[string]string{"linux64": digest(archive)}},
		Platform: "linux64",
		sources:  sources,
		client:   http.DefaultClient,
	}
}

func TestInstallFallsBackToTheMirrorAndSharesTheBuild(t *testing.T) {
	archive := fakeArchive(t, "1.2.3.4", nil)
	broken := serveArchive(t, http.StatusNotFound, nil)
	mirror := serveArchive(t, http.StatusOK, archive)
	installer := testInstaller(t, archive, broken, mirror)
	var log bytes.Buffer
	installer.Log = &log

	if err := installer.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !installer.Installed(context.Background()) {
		t.Fatal("the pinned build is not installed")
	}
	if !strings.Contains(log.String(), "from the next source") {
		t.Fatalf("the fallback was not logged: %q", log.String())
	}
	info, _ := os.Stat(installer.Binary())
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("chrome mode %v, want everyone to run it", info.Mode().Perm())
	}
	resources, _ := os.Stat(filepath.Join(installer.Dir, "chrome", "resources.pak"))
	if resources.Mode().Perm() != 0o644 {
		t.Fatalf("resources mode %v, want everyone to read it", resources.Mode().Perm())
	}
	leftovers, _ := filepath.Glob(filepath.Join(installer.Dir, ".chrome-*"))
	if len(leftovers) != 0 {
		t.Fatalf("staging left behind: %v", leftovers)
	}
}

func TestInstallKeepsAWorkingBuildWhenTheDownloadIsWrong(t *testing.T) {
	good := fakeArchive(t, "1.2.3.4", nil)
	tampered := fakeArchive(t, "6.6.6.6", nil)
	installer := testInstaller(t, good, serveArchive(t, http.StatusOK, tampered))
	installer.Pins.Version = "9.9.9.9"
	os.MkdirAll(filepath.Join(installer.Dir, "chrome"), 0o755)
	os.WriteFile(installer.Binary(), []byte("#!/bin/sh\necho 'Google Chrome for Testing 1.2.3.4'\n"), 0o755)

	err := installer.Install(context.Background())
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("expected a digest failure, got %v", err)
	}
	if out, _ := os.ReadFile(installer.Binary()); !strings.Contains(string(out), "1.2.3.4") {
		t.Fatal("the working build was replaced")
	}
}

func TestInstallSkipsAnInstalledBuild(t *testing.T) {
	installer := testInstaller(t, nil, "http://127.0.0.1:1/unreachable.zip")
	os.MkdirAll(filepath.Join(installer.Dir, "chrome"), 0o755)
	os.WriteFile(installer.Binary(), []byte("#!/bin/sh\necho 'Google Chrome for Testing 1.2.3.4'\n"), 0o755)
	if err := installer.Install(context.Background()); err != nil {
		t.Fatalf("an installed build needs no download: %v", err)
	}
}

func TestUnzipRefusesLinksAndEscapes(t *testing.T) {
	for name, add := range map[string]func(*zip.Writer){
		"link": func(w *zip.Writer) {
			header := &zip.FileHeader{Name: "chrome-linux64/link"}
			header.SetMode(fs.ModeSymlink | 0o777)
			f, _ := w.CreateHeader(header)
			f.Write([]byte("/etc/passwd"))
		},
		"escape": func(w *zip.Writer) {
			f, _ := w.Create("../outside")
			f.Write([]byte("x"))
		},
	} {
		archive := filepath.Join(t.TempDir(), "a.zip")
		os.WriteFile(archive, fakeArchive(t, "1.2.3.4", add), 0o600)
		target := filepath.Join(t.TempDir(), "out")
		if err := unzip(archive, target); err == nil {
			t.Errorf("%s: expected unzip to refuse the archive", name)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(target), "outside")); err == nil {
			t.Errorf("%s: a file was written outside the target", name)
		}
	}
}
