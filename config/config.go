package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	DefaultRefreshInterval = 30
	DefaultLogPollInterval = 2
)

type Config struct {
	GitlabURL       string `yaml:"gitlab_url"`
	Token           string `yaml:"token"`
	DefaultProject  string `yaml:"default_project"`
	RefreshInterval int    `yaml:"refresh_interval"`
	LogPollInterval int    `yaml:"log_poll_interval"`
}

func (c *Config) applyDefaults() {
	if c.RefreshInterval == 0 {
		c.RefreshInterval = DefaultRefreshInterval
	}
	if c.LogPollInterval == 0 {
		c.LogPollInterval = DefaultLogPollInterval
	}
}

func (c *Config) Validate() error {
	if c.GitlabURL == "" {
		return fmt.Errorf("gitlab_url is required")
	}
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	return nil
}

// ResolvePath returns the config file path: override if non-empty, else
// $XDG_CONFIG_HOME/glide/config.yaml, else ~/.config/glide/config.yaml.
func ResolvePath(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "glide", "config.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, ".config", "glide", "config.yaml"), nil
}

// Load reads and parses the config at path. Missing file returns os.ErrNotExist
// so callers can trigger the wizard.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.applyDefaults()
	return &cfg, nil
}

// Save writes cfg to path, creating parent dirs with 0o700 and the file with 0o600
// because it contains a token.
func Save(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
