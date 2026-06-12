// Package project reads and writes project.yaml in the working directory tree.
package project

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config is the per-project metadata written alongside local files.
type Config struct {
	Type         string `yaml:"type"`         // course | playlist | video
	ID           int    `yaml:"id"`
	Organization string `yaml:"organization,omitempty"`
}

const filename = "project.yaml"

// Read walks up from dir looking for project.yaml; returns os.ErrNotExist if none found.
func Read(dir string) (*Config, error) {
	for {
		p := filepath.Join(dir, filename)
		data, err := os.ReadFile(p)
		if err == nil {
			var cfg Config
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return nil, fmt.Errorf("parsing %s: %w", p, err)
			}
			return &cfg, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil, os.ErrNotExist
}

// ReadCwd calls Read from the current working directory.
func ReadCwd() (*Config, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return Read(dir)
}

// Write writes cfg to project.yaml in dir, creating it if absent.
func Write(dir string, cfg Config) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, filename), data, 0o644)
}
