package playlist

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/prompt"
	"github.com/jasongtaylor/studio-cli/internal/scaffold"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var initDir string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactively create a playlist and scaffold its local directory",
	Long: `Prompt for playlist fields, create the record via the API, then write a
project.yaml in the target directory (--dir or the current directory).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("New playlist — press Enter to accept [defaults].")
		fmt.Println()

		title := prompt.Required("Title")
		description := prompt.Ask("Description", "")
		visibility := prompt.Ask("Visibility (public/unlisted/private)", "private")
		ytID := prompt.Ask("YouTube playlist ID", "")
		relPath := prompt.Ask("Relative path (blank = slug)", "")

		req := services.PlaylistCreate{
			Title:       title,
			Description: description,
			Visibility:  visibility,
		}
		if ytID != "" {
			req.YouTubePlaylistID = ytID
		}
		if relPath != "" {
			req.RelativePath = relPath
		}

		p, err := client().Create(req)
		if err != nil {
			return fmt.Errorf("creating playlist: %w", err)
		}
		fmt.Printf("\nCreated playlist %d: %s (%s)\n", p.ID, p.Title, p.Slug)

		root := initDir
		if root == "" {
			cfg := shared.Cfg()
			root = cfg.Roots["playlists"]
		}
		if root == "" {
			root, err = os.Getwd()
			if err != nil {
				return err
			}
		}

		entry := scaffold.PlaylistEntry{
			ID:           p.ID,
			Slug:         p.Slug,
			RelativePath: p.RelativePath,
			Organization: shared.Org(),
		}
		results, err := scaffold.ApplyPlaylists(root, []scaffold.PlaylistEntry{entry})
		if err != nil {
			return fmt.Errorf("scaffolding directory: %w", err)
		}
		r := results[0]
		if r.Err != nil {
			fmt.Fprintf(os.Stderr, "Warning: scaffold failed: %v\n", r.Err)
		} else {
			fmt.Printf("Directory: %s\n", r.Dir)
		}
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initDir, "dir", "", "Root directory for the new playlist (default: playlists root from config)")
}
