package greetings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// visitsFile lives in the instance's DataDir, the only storage a backend can
// rely on: the process is killed on stop and restarted lazily, so memory alone
// would lose the counter.
const visitsFile = "visits.json"

// readVisits tolerates a missing DataDir, file, or unreadable content: a fresh
// install and a damaged one both start at zero instead of failing Init.
func readVisits(dataDir string) int {
	if dataDir == "" {
		return 0
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, visitsFile))
	if err != nil {
		return 0
	}
	var state struct {
		Visits int `json:"visits"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return 0
	}
	return state.Visits
}

func writeVisits(dataDir string, visits int) error {
	if dataDir == "" {
		return fmt.Errorf("no data directory")
	}
	raw, err := json.Marshal(map[string]int{"visits": visits})
	if err != nil {
		return err
	}
	// Write beside the target and rename, so a crash cannot truncate the counter.
	temp, err := os.CreateTemp(dataDir, visitsFile+".*")
	if err != nil {
		return err
	}
	_, err = temp.Write(raw)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(temp.Name(), 0o600)
	}
	if err == nil {
		err = os.Rename(temp.Name(), filepath.Join(dataDir, visitsFile))
	}
	if err != nil {
		_ = os.Remove(temp.Name())
	}
	return err
}
