package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/config"
)

func TestDefaults(t *testing.T) {
	d := config.Defaults()
	if d.Organization != "default" {
		t.Errorf("expected default org, got %q", d.Organization)
	}
	if d.APIs["videos"] == "" {
		t.Error("expected videos API URL in defaults")
	}
}

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg := config.Defaults()
	cfg.Organization = "test-org"
	cfg.APIs["videos"] = "http://videos.local"

	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Organization != "test-org" {
		t.Errorf("org: got %q, want test-org", loaded.Organization)
	}
	if loaded.APIs["videos"] != "http://videos.local" {
		t.Errorf("videos url: got %q", loaded.APIs["videos"])
	}
}

func TestLoadMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load on missing config: %v", err)
	}
	if cfg.Organization != "default" {
		t.Errorf("expected defaults when file absent")
	}
}

func TestResolveOrganization(t *testing.T) {
	cfg := config.Config{Organization: "cfg-org"}
	cases := []struct {
		id, name string
		want     string
	}{
		{"", "", "cfg-org"},
		{"", "name-org", "name-org"},
		{"id-org", "name-org", "id-org"},
		{"", "", "cfg-org"},
	}
	for _, c := range cases {
		got := config.ResolveOrganization(c.id, c.name, cfg)
		if got != c.want {
			t.Errorf("ResolveOrganization(%q, %q) = %q, want %q", c.id, c.name, got, c.want)
		}
	}
}

func TestServiceURL(t *testing.T) {
	cfg := config.Config{APIs: map[string]string{"videos": "http://custom:9999"}}
	if got := config.ServiceURL("videos", cfg); got != "http://custom:9999" {
		t.Errorf("got %q", got)
	}
	// fallback
	cfg2 := config.Config{}
	if got := config.ServiceURL("videos", cfg2); got != "http://localhost:5003" {
		t.Errorf("fallback got %q", got)
	}
}

func TestLegacyCmanPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	// No file → not found
	_, found := config.LegacyCmanPath()
	if found {
		t.Error("expected not found")
	}

	// Create the file
	p := filepath.Join(dir, ".cman.yaml")
	os.WriteFile(p, []byte("organization: legacy\n"), 0o644)
	got, found := config.LegacyCmanPath()
	if !found {
		t.Error("expected found after creating .cman.yaml")
	}
	if got != p {
		t.Errorf("path: got %q, want %q", got, p)
	}
}
