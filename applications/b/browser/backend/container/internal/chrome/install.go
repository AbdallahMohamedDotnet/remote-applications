package chrome

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	upstreamURL = "https://storage.googleapis.com/chrome-for-testing-public/%s/%s/%s"
	// mirrorURL is the marketplace's copy of the same archives, used when
	// Google's bucket cannot be reached.
	mirrorURL        = "https://github.com/futrx-com/remote-applications/releases/download/browser-chrome-%s/%s"
	downloadAttempts = 3
	downloadTimeout  = 5 * time.Minute
)

// Installer puts the pinned Chrome for Testing build at <Dir>/chrome.
type Installer struct {
	Dir      string
	Pins     Pins
	Platform string
	Log      io.Writer
	// sources lists where the archive is fetched from, in order. Empty means
	// Google's bucket, then the marketplace mirror.
	sources []string
	client  *http.Client
	// retryWait is the first pause between attempts; zero means a second.
	retryWait time.Duration
}

func (i Installer) retryDelay() time.Duration {
	if i.retryWait > 0 {
		return i.retryWait
	}
	return time.Second
}

// Binary is the installed Chromium executable.
func (i Installer) Binary() string {
	return filepath.Join(i.Dir, "chrome", "chrome")
}

func (i Installer) archiveName() string {
	return "chrome-" + i.Platform
}

// Installed reports whether the pinned build is already in place.
func (i Installer) Installed(ctx context.Context) bool {
	output, err := exec.CommandContext(ctx, i.Binary(), "--version").Output()
	return err == nil && bytes.Contains(output, []byte("Chrome for Testing "+i.Pins.Version))
}

// Install downloads, verifies and unpacks the pinned build unless it is
// already installed. A partial download never replaces a working install.
func (i Installer) Install(ctx context.Context) error {
	if i.Installed(ctx) {
		return nil
	}
	digest := i.Pins.SHA256[i.Platform]
	if digest == "" {
		return fmt.Errorf("chrome.json has no digest for %s", i.Platform)
	}
	if err := os.MkdirAll(i.Dir, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(i.Dir, ".chrome-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	archive := filepath.Join(stage, i.archiveName()+".zip")
	if err := i.download(ctx, archive, digest); err != nil {
		return err
	}
	unpacked := filepath.Join(stage, "unpacked")
	if err := unzip(archive, unpacked); err != nil {
		return fmt.Errorf("unpack %s: %w", filepath.Base(archive), err)
	}
	installed := filepath.Join(i.Dir, "chrome")
	if err := os.RemoveAll(installed); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(unpacked, i.archiveName()), installed); err != nil {
		return fmt.Errorf("install Chromium: %w", err)
	}
	if err := shareReadable(i.Dir); err != nil {
		return err
	}
	if !i.Installed(ctx) {
		return fmt.Errorf("%s is not Chrome for Testing %s", i.Binary(), i.Pins.Version)
	}
	return nil
}

func (i Installer) download(ctx context.Context, file, digest string) error {
	name := i.archiveName() + ".zip"
	sources := i.sources
	if len(sources) == 0 {
		sources = []string{
			fmt.Sprintf(upstreamURL, i.Pins.Version, i.Platform, name),
			fmt.Sprintf(mirrorURL, i.Pins.Version, name),
		}
	}
	client := i.client
	if client == nil {
		client = &http.Client{Timeout: downloadTimeout}
	}
	var failure error
	for index, source := range sources {
		if index > 0 {
			fmt.Fprintf(i.logger(), "%v; downloading %s from the next source\n", failure, name)
		}
		for attempt := 1; attempt <= downloadAttempts; attempt++ {
			failure = fetch(ctx, client, source, file, digest)
			if failure == nil || errors.Is(failure, errPermanent) || ctx.Err() != nil {
				break
			}
			if attempt < downloadAttempts {
				time.Sleep(time.Duration(attempt) * i.retryDelay())
			}
		}
		if failure == nil {
			return nil
		}
	}
	return failure
}

var (
	errDigest = errors.New("SHA-256 mismatch")
	// errPermanent marks a failure that retrying the same source cannot fix.
	errPermanent = errors.New("not retried")
)

// fetch downloads source into file and checks its SHA-256 while writing.
func fetch(ctx context.Context, client *http.Client, source, file, digest string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download %s: %w", source, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		// Like curl --retry: only timeouts, rate limits and server errors
		// are worth another attempt.
		transient := response.StatusCode >= 500 || response.StatusCode == http.StatusRequestTimeout ||
			response.StatusCode == http.StatusTooManyRequests
		if transient {
			return fmt.Errorf("download %s: %s", source, response.Status)
		}
		return fmt.Errorf("download %s: %s (%w)", source, response.Status, errPermanent)
	}
	out, err := os.Create(file)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, hash), response.Body)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("download %s: %w", source, err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != digest {
		return fmt.Errorf("download %s: %w (got %s): %w", source, errDigest, got, errPermanent)
	}
	return nil
}

// unzip unpacks regular files and directories, keeping their permission
// bits. Links and paths that leave dir are refused.
func unzip(archive, dir string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	root := filepath.Clean(dir) + string(filepath.Separator)
	for _, entry := range reader.File {
		target := filepath.Join(dir, entry.Name)
		if !strings.HasPrefix(target+string(filepath.Separator), root) {
			return fmt.Errorf("%s leaves the archive", entry.Name)
		}
		mode := entry.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case mode.IsRegular():
			if err := extract(entry, target, mode.Perm()); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s is not a regular file", entry.Name)
		}
	}
	return nil
}

func extract(entry *zip.File, target string, perm fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}

// shareReadable gives everyone read access, and search or execute access
// where the owner has it: the unprivileged browser user runs Chromium.
func shareReadable(dir string) error {
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		mode := info.Mode().Perm() | 0o444
		if entry.IsDir() || mode&0o100 != 0 {
			mode |= 0o111
		}
		return os.Chmod(path, mode)
	})
}

func (i Installer) logger() io.Writer {
	if i.Log == nil {
		return io.Discard
	}
	return i.Log
}
