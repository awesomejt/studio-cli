package course

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var (
	listStatus   string
	listCategory string
	listPlatform string
	listQ        string
	listJSON     bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List courses",
	RunE: func(cmd *cobra.Command, args []string) error {
		courses, err := client().List(listStatus, listCategory, listPlatform, listQ)
		if err != nil {
			return err
		}
		if listJSON {
			return output.JSON(courses)
		}
		rows := make([][]string, len(courses))
		for i, c := range courses {
			rows[i] = []string{
				fmt.Sprint(c.ID), c.Title, c.Abbreviation, c.Slug, c.Status, c.Category,
			}
		}
		output.Table([]string{"ID", "TITLE", "ABBR", "SLUG", "STATUS", "CATEGORY"}, rows)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status")
	listCmd.Flags().StringVar(&listCategory, "category", "", "Filter by category")
	listCmd.Flags().StringVar(&listPlatform, "platform", "", "Filter by target platform")
	listCmd.Flags().StringVarP(&listQ, "query", "q", "", "Search title")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output as JSON")
}
