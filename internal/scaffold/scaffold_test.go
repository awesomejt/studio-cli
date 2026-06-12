package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/scaffold"
)

func TestBuildPlanNewEntries(t *testing.T) {
	root := t.TempDir()
	entries := []scaffold.VideoEntry{
		{ID: 1, Slug: "intro", Organization: "default"},
		{ID: 2, Slug: "advanced", RelativePath: "advanced-go", Organization: "default"},
	}

	plans, err := scaffold.BuildPlan(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("expected 2 plans, got %d", len(plans))
	}
	for _, p := range plans {
		if p.Exists {
			t.Errorf("expected dir not to exist yet: %s", p.Dir)
		}
	}
}

func TestApplyCreatesDirectories(t *testing.T) {
	root := t.TempDir()
	entries := []scaffold.VideoEntry{
		{ID: 1, Slug: "intro", Organization: "default"},
	}

	results, err := scaffold.Apply(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Err != nil {
		t.Fatalf("unexpected error: %v", results[0].Err)
	}
	if !results[0].Created {
		t.Error("expected project.yaml to be created")
	}

	py := filepath.Join(root, "intro", "project.yaml")
	if _, err := os.Stat(py); err != nil {
		t.Errorf("project.yaml not found: %v", err)
	}
}

func TestApplyDoesNotOverwriteExistingProjectYAML(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "existing")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	py := filepath.Join(dir, "project.yaml")
	original := []byte("type: video\nid: 999\n")
	if err := os.WriteFile(py, original, 0o644); err != nil {
		t.Fatal(err)
	}

	entries := []scaffold.VideoEntry{
		{ID: 1, Slug: "existing", Organization: "default"},
	}
	results, err := scaffold.Apply(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Created {
		t.Error("should not have marked as created when file already exists")
	}

	got, _ := os.ReadFile(py)
	if string(got) != string(original) {
		t.Error("project.yaml was overwritten")
	}
}

func TestApplyUsesRelativePath(t *testing.T) {
	root := t.TempDir()
	entries := []scaffold.VideoEntry{
		{ID: 5, Slug: "my-video", RelativePath: "videos/my-video", Organization: "default"},
	}
	results, err := scaffold.Apply(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	expected := filepath.Join(root, "videos", "my-video")
	if results[0].Dir != expected {
		t.Errorf("expected dir %s, got %s", expected, results[0].Dir)
	}
}
