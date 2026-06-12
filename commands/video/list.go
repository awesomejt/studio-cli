package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var (
	listStatus   string
	listPlatform string
	listSearch   string
	listJSON     bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List videos",
	RunE: func(cmd *cobra.Command, args []string) error {
		videos, err := client().List(listStatus, listPlatform, listSearch)
		if err != nil {
			return err
		}
		if listJSON {
			return output.JSON(videos)
		}
		rows := make([][]string, len(videos))
		for i, v := range videos {
			dur := ""
			if v.DurationSeconds != nil {
				dur = fmt.Sprintf("%ds", *v.DurationSeconds)
			}
			rows[i] = []string{
				fmt.Sprintf("%d", v.ID),
				v.Title,
				v.Slug,
				v.Status,
				v.TargetPlatform,
				dur,
			}
		}
		output.Table([]string{"ID", "TITLE", "SLUG", "STATUS", "PLATFORM", "DURATION"}, rows)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status")
	listCmd.Flags().StringVar(&listPlatform, "platform", "", "Filter by platform")
	listCmd.Flags().StringVarP(&listSearch, "search", "s", "", "Search title")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output as JSON")
}
