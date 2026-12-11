// Package chrome installs the pinned Chrome for Testing build and runs it:
// the supervised headless Chromium every viewer and agent shares.
package chrome

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
)

// chrome.json pins the Chrome for Testing build. The marketplace release
// workflow (tools/publish-browser-chrome) mirrors the same archives.
//
//go:embed chrome.json
var pinsJSON []byte

// Pins is the pinned Chrome for Testing version and archive digests.
type Pins struct {
	Version string            `json:"version"`
	SHA256  map[string]string `json:"sha256"`
}

var (
	versionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){3}$`)
	digestPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// LoadPins returns the embedded pins.
func LoadPins() (Pins, error) {
	var pins Pins
	if err := json.Unmarshal(pinsJSON, &pins); err != nil {
		return Pins{}, fmt.Errorf("read chrome.json: %w", err)
	}
	if !versionPattern.MatchString(pins.Version) {
		return Pins{}, fmt.Errorf("chrome.json: invalid version %q", pins.Version)
	}
	for platform, digest := range pins.SHA256 {
		if !digestPattern.MatchString(digest) {
			return Pins{}, fmt.Errorf("chrome.json: invalid %s digest", platform)
		}
	}
	return pins, nil
}

// Platform is Chrome for Testing's name for a Go architecture.
func Platform(goarch string) (string, error) {
	switch goarch {
	case "amd64":
		return "linux64", nil
	case "arm64":
		return "linux-arm64", nil
	}
	return "", fmt.Errorf("unsupported architecture: %s", goarch)
}
