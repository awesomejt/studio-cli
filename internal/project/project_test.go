package project_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/project"
)

func TestWriteRead(t *testing.T) {
	dir := t.TempDir()
	cfg := project.Config{Type: "video", ID: 42, Organization: "test-org"}

	if err := project.Write(dir, cfg); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got, err := project.Read(dir)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.Type != "video" || got.ID != 42 || got.Organization != "test-org" {
		t.Errorf("unexpected config: %+v", got)
	}
}

func TestReadWalksUp(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b", "c")
	os.MkdirAll(sub, 0o755)

	project.Write(root, project.Config{Type: "course", ID: 1})

	got, err := project.Read(sub)
	if err != nil {
		t.Fatalf("Read from subdir: %v", err)
	}
	if got.Type != "course" {
		t.Errorf("got type %q", got.Type)
	}
}

func TestReadNotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := project.Read(dir)
	if err != os.ErrNotExist {
		t.Errorf("expected ErrNotExist, got %v", err)
	}
}
