package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	APIURL          string  `json:"api_url"`
	Theme           string  `json:"theme"`
	AutoSync        bool    `json:"auto_sync"`
	SyncInterval    int     `json:"sync_interval"`
	OfflineMode     bool    `json:"offline_mode"`
	Notifications   bool    `json:"notifications"`
	CurrentUsername *string `json:"current_username,omitempty"`
}

func DefaultConfig() *Config {
	return &Config{
		APIURL:        "https://habitmcp.com/api",
		Theme:         "dark",
		AutoSync:      true,
		SyncInterval:  300,
		OfflineMode:   false,
		Notifications: true,
	}
}

func GetConfigDir() (string, error) {
	var configDir string

	if os.Getenv("XDG_CONFIG_HOME") != "" {
		configDir = filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "habitmcp")
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config", "habitmcp")
	}

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return configDir, nil
}

func GetConfigFile() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.json"), nil
}

func Load() (*Config, error) {
	configFile, err := GetConfigFile()
	if err != nil {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), nil
	}

	return &cfg, nil
}

func (c *Config) Save() error {
	configFile, err := GetConfigFile()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configFile, data, 0644)
}
