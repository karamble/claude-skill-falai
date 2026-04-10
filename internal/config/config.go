// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	configDir  = ".config/falai"
	configFile = "config.yaml"
)

// Config holds the fal.ai skill configuration.
type Config struct {
	APIKey          string `yaml:"api_key"`
	DefaultOutputDir string `yaml:"default_output_dir,omitempty"`
	Timeout         int    `yaml:"timeout,omitempty"`
	Debug           bool   `yaml:"debug,omitempty"`
}

// ConfigPath returns the full path to the config file.
func ConfigPath() string {
	return filepath.Join(os.Getenv("HOME"), configDir, configFile)
}

// ConfigDirPath returns the full path to the config directory.
func ConfigDirPath() string {
	return filepath.Join(os.Getenv("HOME"), configDir)
}

// Load reads the configuration from disk and environment.
// Environment variable FALAI_API_KEY overrides the file value.
func Load() (*Config, error) {
	cfg := &Config{
		Timeout: 300,
	}

	// Try reading the config file
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", path, err)
		}
	}

	// Environment variable overrides file
	if envKey := os.Getenv("FALAI_API_KEY"); envKey != "" {
		cfg.APIKey = envKey
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("no API key configured; set FALAI_API_KEY or add api_key to %s", path)
	}

	if cfg.Timeout <= 0 {
		cfg.Timeout = 300
	}

	return cfg, nil
}

// WriteConfig creates or updates the config file with the given API key.
func WriteConfig(apiKey string) error {
	dir := ConfigDirPath()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	cfg := Config{
		APIKey:  apiKey,
		Timeout: 300,
	}

	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	path := ConfigPath()
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}
