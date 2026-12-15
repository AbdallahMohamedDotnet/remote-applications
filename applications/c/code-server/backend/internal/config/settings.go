package config

import "time"

const (
	SettingsCommand  = "/usr/local/bin/code-server-settings"
	MaxSettingsBytes = 128 << 10
	ContainerTimeout = 15 * time.Second
	ActiveSettings   = "/root/.local/share/code-server/User/settings.json"
)
