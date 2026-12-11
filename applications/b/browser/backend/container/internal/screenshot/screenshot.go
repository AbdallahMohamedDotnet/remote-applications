// Package screenshot saves Browser captures where the person or agent who
// asked for them, and nobody else, can read them.
package screenshot

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Dir is where captures are saved: browser/ in the system temporary directory.
func Dir() string {
	return filepath.Join(os.TempDir(), "browser")
}

// Save writes png to Dir. An empty name picks a unique one. Saving never
// replaces an existing file, and refuses a directory another user could read
// or own.
func Save(png []byte, name string) (string, error) {
	filename := filepath.Base(name)
	if name == "" {
		filename = "browser-" + rand.Text() + ".png"
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".png") {
		return "", errors.New("Use a .png filename.")
	}
	dir := Dir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !ok || int(stat.Uid) != os.Getuid() || info.Mode().Perm()&0o077 != 0 {
		return "", errors.New("The Browser screenshot directory must be private and owned by the current user.")
	}
	file := filepath.Join(dir, filename)
	out, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("%s already exists.", file)
		}
		return "", err
	}
	_, err = out.Write(png)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	return file, nil
}
