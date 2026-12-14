package settings

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// migrate gives editor changes priority over the previous single-file backup.
// Only a fresh install parses settings. Existing files may contain JSON comments.
func (d directories) migrate(seed, name string) error {
	durable := filepath.Join(d.root, "User")
	if err := os.MkdirAll(durable, 0700); err != nil {
		return err
	}
	if err := os.Chmod(d.root, 0700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(d.active), 0755); err != nil {
		return err
	}
	current, err := os.Lstat(d.active)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	linked := false
	if current != nil {
		source, err := filepath.EvalSymlinks(d.active)
		if err != nil {
			return err
		}
		dest, err := filepath.EvalSymlinks(durable)
		if err != nil {
			return err
		}
		linked = source == dest
		if !linked {
			// Merge profiles, keybindings and extension state, including hidden files.
			if err := exec.Command("cp", "-a", "--", source+"/.", durable).Run(); err != nil {
				return err
			}
		}
	}
	if err := os.Chmod(durable, 0700); err != nil {
		return err
	}
	legacy := filepath.Join(d.root, "settings.json")
	target := filepath.Join(durable, "settings.json")
	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		data, err := os.ReadFile(legacy)
		switch {
		case errors.Is(err, os.ErrNotExist):
			err = writeSettings(durable, []byte(seed), name)
		case err == nil:
			err = os.WriteFile(target, data, 0600)
		}
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if err := os.Chmod(target, 0600); err != nil {
		return err
	}
	if !linked {
		if err := replaceDirectory(d.active, durable, current != nil); err != nil {
			return err
		}
	}
	if err := os.Remove(legacy); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// replaceDirectory keeps the original until the replacement link is in place.
func replaceDirectory(active, durable string, exists bool) error {
	if !exists {
		return os.Symlink(durable, active)
	}
	backup, err := os.MkdirTemp(filepath.Dir(active), ".User-migration-")
	if err != nil {
		return err
	}
	saved := filepath.Join(backup, "User")
	if err := os.Rename(active, saved); err != nil {
		os.Remove(backup)
		return err
	}
	if err := os.Symlink(durable, active); err != nil {
		restore := os.Rename(saved, active)
		os.Remove(backup)
		return errors.Join(err, restore)
	}
	return os.RemoveAll(backup)
}
