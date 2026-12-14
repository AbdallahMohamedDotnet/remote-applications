// Package settings manages Code Server's persistent User directory inside the project.
package settings

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type directories struct {
	root   string
	active string
}

// Run keeps paths fixed and accepts editor content only through stdin or the install environment.
func Run(args []string, input io.Reader, getenv func(string) string) error {
	dirs := directories{
		root:   "/workspace/.remote/code-server",
		active: "/root/.local/share/code-server/User",
	}
	if len(args) == 1 {
		switch args[0] {
		case "migrate":
			return dirs.migrate(getenv("CODE_SERVER_SETTINGS_JSON"), getenv("CODE_SERVER_WS_NAME"))
		case "write":
			raw, err := io.ReadAll(input)
			if err != nil {
				return err
			}
			name, err := os.Hostname()
			if err != nil {
				return err
			}
			return writeSettings(dirs.active, raw, name)
		}
	}
	return errors.New("usage: code-server-settings migrate|write")
}

// writeSettings atomically replaces the file inside User so the directory link survives.
func writeSettings(dir string, raw []byte, name string) error {
	var values map[string]json.RawMessage
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return errors.New("Code Server settings must be a JSON object")
	}
	var title string
	if json.Unmarshal(values["window.title"], &title) == nil && title == "${rootPath}" {
		values["window.title"], _ = json.Marshal(name)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	encoder := json.NewEncoder(temp)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(values); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(dir, "settings.json"))
}
