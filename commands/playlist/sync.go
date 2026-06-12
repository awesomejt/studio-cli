package playlist

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/scaffold"
)

var syncDryRun bool
var syncRoot string

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync local playlist directories from the API",
	Long: `Fetch all playlists from the API and create missing local directories.
Each playlist gets a subdirectory under --root (default: playlists root from config)
containing a project.yaml with the playlist ID and organization.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		root := syncRoot
		if root == "" {
			cfg := shared.Cfg()
			root = cfg.Roots["playlists"]
		}
		if root == "" {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			root = dir
		}

		playlists, err := client().List("", "", "")
		if err != nil {
			return err
		}

		entries := make([]scaffold.PlaylistEntry, len(playlists))
		for i, p := range playlists {
			entries[i] = scaffold.PlaylistEntry{
				ID:           p.ID,
				Slug:         p.Slug,
				RelativePath: p.RelativePath,
				Organization: shared.Org(),
			}
		}

		if syncDryRun {
			plans, err := scaffold.BuildPlaylistPlan(root, entries)
			if err != nil {
				return err
			}
			rows := make([][]string, len(plans))
			for i, p := range plans {
				action := "create"
				if p.Exists && p.HasPY {
					action = "skip"
				} else if p.Exists {
					action = "add project.yaml"
				}
				rows[i] = []string{entries[i].Slug, action, p.Dir}
			}
			output.Table([]string{"SLUG", "ACTION", "PATH"}, rows)
			return nil
		}

		results, err := scaffold.ApplyPlaylists(root, entries)
		if err != nil {
			return err
		}
		rows := make([][]string, len(results))
		for i, r := range results {
			action := "exists"
			if r.Created {
				action = "created"
			}
			if r.Err != nil {
				action = fmt.Sprintf("error: %v", r.Err)
			}
			rows[i] = []string{r.Slug, action, r.Dir}
		}
		output.Table([]string{"SLUG", "ACTION", "PATH"}, rows)
		return nil
	},
}

func init() {
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", false, "Show what would be created without writing")
	syncCmd.Flags().StringVar(&syncRoot, "root", "", "Root directory (default: playlists root from config)")
}
