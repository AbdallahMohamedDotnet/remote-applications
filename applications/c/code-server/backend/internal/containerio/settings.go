package containerio

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"futrx.local/catalog/applications/code-server/backend/internal/config"
)

func ReadSettings(container string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), config.ContainerTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, "lxc", "exec", container, "--", "cat", config.ActiveSettings).Output()
	if err != nil {
		return nil, fmt.Errorf("read settings in project container: %w", err)
	}
	return output, nil
}

func WriteSettings(container string, content []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), config.ContainerTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "lxc", "exec", container, "--", config.SettingsCommand, "write")
	command.Stdin = bytes.NewReader(content)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("write settings in project container: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
