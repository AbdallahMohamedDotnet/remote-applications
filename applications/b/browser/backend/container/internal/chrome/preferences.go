package chrome

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
)

// EnableSessionRestore sets Chromium's "continue where you left off" startup
// preference, so open tabs and session cookies survive the idle shutdown.
// Every other preference is kept as it was; numbers keep their exact text.
// A file that is not valid JSON is left untouched and reported.
func EnableSessionRestore(path string) error {
	preferences := map[string]any{}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		value, err := decodeJSON(raw)
		if err != nil {
			return err
		}
		if object, ok := value.(map[string]any); ok {
			preferences = object
		}
	}
	session, ok := preferences["session"].(map[string]any)
	if !ok {
		session = map[string]any{}
	}
	session["restore_on_startup"] = json.Number("1")
	preferences["session"] = session

	encoded, err := json.Marshal(preferences)
	if err != nil {
		return err
	}
	temporary := path + ".remote-browser-tmp"
	if err := os.WriteFile(temporary, encoded, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func decodeJSON(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("Preferences has data after its JSON value")
	}
	return value, nil
}
