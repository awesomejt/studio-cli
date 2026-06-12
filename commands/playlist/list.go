package playlist

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var listStatus, listVisibility, listQ string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List playlists",
	RunE: func(cmd *cobra.Command, args []string) error {
		playlists, err := client().List(listStatus, listVisibility, listQ)
		if err != nil {
			return err
		}
		rows := make([][]string, len(playlists))
		for i, p := range playlists {
			rows[i] = []string{
				fmt.Sprint(p.ID), p.Title, p.Slug, p.Status, p.Visibility,
			}
		}
		output.Table([]string{"ID", "TITLE", "SLUG", "STATUS", "VISIBILITY"}, rows)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status")
	listCmd.Flags().StringVar(&listVisibility, "visibility", "", "Filter by visibility")
	listCmd.Flags().StringVarP(&listQ, "query", "q", "", "Search title")
}
