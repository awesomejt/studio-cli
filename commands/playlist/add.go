package playlist

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

var addCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "Create a new playlist",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		req := services.PlaylistCreate{Title: title}
		p, err := client().Create(req)
		if err != nil {
			return err
		}
		fmt.Printf("Created playlist %d: %s (%s)\n", p.ID, p.Title, p.Slug)
		return nil
	},
}
