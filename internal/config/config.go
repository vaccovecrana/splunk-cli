package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

const (
	serviceName = "splunk-cli"
	configFile  = "config.json"
)

// config represents the splunk-cli configuration
type config struct {
	Host     string `json:"host"`
	Token    string `json:"token,omitempty"`
	App      string `json:"app,omitempty"`
	Username string `json:"username,omitempty"`
}

// getConfigPath returns the path to the config file (~/.config/splunk-cli/config.json)
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".config", "splunk-cli", configFile)
	return configPath, nil
}

// SaveConfig saves the host, token, app and username to the config file
func SaveConfig(host, token, app, username string) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	// Create config directory if it doesn't exist
	configDirPath := filepath.Dir(configPath)
	if err := os.MkdirAll(configDirPath, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	cfg := config{Host: host, Token: token, App: app, Username: username}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// LoadConfig loads the host, token, app and username from the config file
func LoadConfig() (host, token, app, username string, err error) {
	configPath, err := getConfigPath()
	if err != nil {
		return "", "", "", "", err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return "", "", "", "", fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", "", "", "", fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg.Host, cfg.Token, cfg.App, cfg.Username, nil
}

// SaveToken saves the token to the keyring
func SaveToken(host, token string) error {
	return keyring.Set(serviceName, host, token)
}

// LoadToken loads the token from the keyring
func LoadToken(host string) (string, error) {
	return keyring.Get(serviceName, host)
}
