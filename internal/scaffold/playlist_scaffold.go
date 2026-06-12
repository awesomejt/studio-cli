package scaffold

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jasongtaylor/studio-cli/internal/project"
)

// PlaylistEntry is the minimal info needed to scaffold a playlist directory.
type PlaylistEntry struct {
	ID           int
	Slug         string
	RelativePath string
	Organization string
}

// BuildPlaylistPlan returns what would be created under root for each entry.
func BuildPlaylistPlan(root string, entries []PlaylistEntry) ([]Plan, error) {
	plans := make([]Plan, 0, len(entries))
	for _, e := range entries {
		dir := filepath.Join(root, playlistDirName(e))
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

// ApplyPlaylists creates missing directories and writes project.yaml for each entry.
// Existing project.yaml files are not overwritten.
func ApplyPlaylists(root string, entries []PlaylistEntry) ([]Result, error) {
	results := make([]Result, 0, len(entries))
	for _, e := range entries {
		dir := filepath.Join(root, playlistDirName(e))
		r := Result{Dir: dir, Slug: e.Slug}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			r.Err = fmt.Errorf("mkdir %s: %w", dir, err)
			results = append(results, r)
			continue
		}

		pyPath := filepath.Join(dir, "project.yaml")
		if _, err := os.Stat(pyPath); os.IsNotExist(err) {
			cfg := project.Config{Type: "playlist", ID: e.ID, Organization: e.Organization}
			if err := project.Write(dir, cfg); err != nil {
				r.Err = fmt.Errorf("writing project.yaml in %s: %w", dir, err)
				results = append(results, r)
				continue
			}
			r.Created = true
		}

		results = append(results, r)
	}
	return results, nil
}

func playlistDirName(e PlaylistEntry) string {
	if e.RelativePath != "" {
		return e.RelativePath
	}
	return e.Slug
}
