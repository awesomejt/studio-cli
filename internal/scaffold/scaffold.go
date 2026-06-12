// Package scaffold generates local directory trees from API records.
package scaffold

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jasongtaylor/studio-cli/internal/project"
)

// VideoEntry is the minimal info needed to scaffold a video directory.
type VideoEntry struct {
	ID           int
	Slug         string
	RelativePath string // preferred dir name; falls back to Slug
	Organization string
}

// Plan describes a single directory action without executing it.
type Plan struct {
	Dir    string // absolute path
	Exists bool   // true if dir already on disk
	HasPY  bool   // true if project.yaml already present
}

// BuildPlan returns what would be created under root for each entry.
func BuildPlan(root string, entries []VideoEntry) ([]Plan, error) {
	plans := make([]Plan, 0, len(entries))
	for _, e := range entries {
		dir := filepath.Join(root, dirName(e))
		info, err := os.Stat(dir)
		exists := err == nil && info.IsDir()
		hasPY := false
		if exists {
			_, err2 := os.Stat(filepath.Join(dir, "project.yaml"))
			hasPY = err2 == nil
		}
		plans = append(plans, Plan{Dir: dir, Exists: exists, HasPY: hasPY})
	}
	return plans, nil
}

// Apply creates missing directories and writes project.yaml for each entry.
// Existing project.yaml files are not overwritten.
func Apply(root string, entries []VideoEntry) ([]Result, error) {
	results := make([]Result, 0, len(entries))
	for _, e := range entries {
		dir := filepath.Join(root, dirName(e))
		r := Result{Dir: dir, Slug: e.Slug}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			r.Err = fmt.Errorf("mkdir %s: %w", dir, err)
			results = append(results, r)
			continue
		}

		pyPath := filepath.Join(dir, "project.yaml")
		if _, err := os.Stat(pyPath); os.IsNotExist(err) {
			cfg := project.Config{Type: "video", ID: e.ID, Organization: e.Organization}
			if err := project.Write(dir, cfg); err != nil {
				r.Err = fmt.Errorf("writing project.yaml: %w", err)
				results = append(results, r)
				continue
			}
			r.Created = true
		}

		results = append(results, r)
	}
	return results, nil
}

// Result reports what happened for one entry.
type Result struct {
	Dir     string
	Slug    string
	Created bool   // project.yaml was newly written
	Err     error
}

func dirName(e VideoEntry) string {
	if e.RelativePath != "" {
		return e.RelativePath
	}
	return e.Slug
}
