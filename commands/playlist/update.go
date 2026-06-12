package playlist

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

var updateTitle, updateStatus, updateVisibility string

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update playlist fields",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		req := services.PlaylistUpdate{
			Title:      updateTitle,
			Status:     updateStatus,
			Visibility: updateVisibility,
		}
		p, err := client().Update(id, req)
		if err != nil {
			return err
		}
		fmt.Printf("Updated playlist %d: %s (%s)\n", p.ID, p.Title, p.Status)
		return nil
	},
}

var archiveCmd = &cobra.Command{
	Use:   "archive <id>",
	Short: "Archive a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		p, err := client().Archive(id)
		if err != nil {
			return err
		}
		fmt.Printf("Archived playlist %d: %s\n", p.ID, p.Title)
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		if err := client().Delete(id); err != nil {
			return err
		}
		fmt.Printf("Deleted playlist %d\n", id)
		return nil
	},
}

func init() {
	updateCmd.Flags().StringVar(&updateTitle, "title", "", "New title")
	updateCmd.Flags().StringVar(&updateStatus, "status", "", "New status")
	updateCmd.Flags().StringVar(&updateVisibility, "visibility", "", "New visibility")
}
