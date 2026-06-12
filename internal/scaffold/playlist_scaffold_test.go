package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/scaffold"
)

func TestBuildPlaylistPlanNewEntries(t *testing.T) {
	root := t.TempDir()
	entries := []scaffold.PlaylistEntry{
		{ID: 1, Slug: "beginners", Organization: "default"},
		{ID: 2, Slug: "advanced", RelativePath: "playlists/advanced", Organization: "default"},
	}

	plans, err := scaffold.BuildPlaylistPlan(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("expected 2 plans, got %d", len(plans))
	}
	for _, p := range plans {
		if p.Exists {
			t.Errorf("expected dir not to exist: %s", p.Dir)
		}
	}
}

func TestApplyPlaylistsCreatesDirectories(t *testing.T) {
	root := t.TempDir()
	entries := []scaffold.PlaylistEntry{
		{ID: 3, Slug: "my-playlist", Organization: "default"},
	}

	results, err := scaffold.ApplyPlaylists(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Err != nil {
		t.Fatalf("unexpected result: %+v", results)
	}
	if !results[0].Created {
		t.Error("expected project.yaml to be created")
	}

	py := filepath.Join(root, "my-playlist", "project.yaml")
	data, err := os.ReadFile(py)
	if err != nil {
		t.Fatalf("project.yaml not found: %v", err)
	}
	if !containsLine(string(data), "type: playlist") {
		t.Errorf("project.yaml missing 'type: playlist':\n%s", data)
	}
}

func TestApplyPlaylistsDoesNotOverwrite(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "existing-playlist")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("type: playlist\nid: 999\n")
	py := filepath.Join(dir, "project.yaml")
	if err := os.WriteFile(py, original, 0o644); err != nil {
		t.Fatal(err)
	}

	results, err := scaffold.ApplyPlaylists(root, []scaffold.PlaylistEntry{
		{ID: 1, Slug: "existing-playlist", Organization: "default"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Created {
		t.Error("should not overwrite existing project.yaml")
	}
	got, _ := os.ReadFile(py)
	if string(got) != string(original) {
		t.Error("project.yaml was overwritten")
	}
}

func TestApplyPlaylistsUsesRelativePath(t *testing.T) {
	root := t.TempDir()
	results, err := scaffold.ApplyPlaylists(root, []scaffold.PlaylistEntry{
		{ID: 5, Slug: "pl", RelativePath: "playlists/my-list", Organization: "default"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "playlists", "my-list")
	if results[0].Dir != want {
		t.Errorf("want dir %s, got %s", want, results[0].Dir)
	}
}
