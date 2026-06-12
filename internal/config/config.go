// Package config loads and saves the studio CLI configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the typed representation of ~/.config/studio/config.yaml.
type Config struct {
	Organization string            `yaml:"organization"`
	APIs         map[string]string `yaml:"apis"`
	Roots        map[string]string `yaml:"roots"`
	ExportFormat string            `yaml:"export_format"`
}

// Defaults returns a Config with sensible out-of-box values.
func Defaults() Config {
	return Config{
		Organization: "default",
		APIs: map[string]string{
			"courses":   "http://localhost:5001",
			"playlists": "http://localhost:5002",
			"videos":    "http://localhost:5003",
		},
		Roots:        map[string]string{},
		ExportFormat: "yaml",
	}
}

// Path returns the canonical config file location.
func Path() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfgDir, "studio", "config.yaml"), nil
}

// Load reads the config file, returning defaults if absent.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Defaults(), err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), fmt.Errorf("reading config: %w", err)
	}

	cfg := Defaults()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parsing config: %w", err)
	}
	return cfg, nil
}

// Save writes cfg to the canonical config file, creating parent dirs as needed.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("serialising config: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}

// ResolveOrganization picks the first non-blank value from the precedence chain:
// explicit id → explicit name → config key → "default".
func ResolveOrganization(id, name string, cfg Config) string {
	for _, v := range []string{id, name, cfg.Organization} {
		if s := strings.TrimSpace(strings.ToLower(v)); s != "" {
			return s
		}
	}
	return "default"
}

// ServiceURL returns the base URL for service (e.g. "videos") from cfg.APIs,
// falling back to the default port for known services.
func ServiceURL(service string, cfg Config) string {
	if u, ok := cfg.APIs[service]; ok && u != "" {
		return strings.TrimRight(u, "/")
	}
	defaults := map[string]string{
		"courses":   "http://localhost:5001",
		"playlists": "http://localhost:5002",
		"videos":    "http://localhost:5003",
	}
	if u, ok := defaults[service]; ok {
		return u
	}
	return ""
}

// LegacyCmanPath returns the path to the legacy ~/.cman.yaml if it exists.
func LegacyCmanPath() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	p := filepath.Join(home, ".cman.yaml")
	_, err = os.Stat(p)
	return p, err == nil
}
