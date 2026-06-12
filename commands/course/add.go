package course

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

var addDescription, addCategory, addPlatform, addStatus, addPath, addAbbr string

var addCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "Create a new course",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		req := services.CourseCreate{
			Title:          title,
			Abbreviation:   addAbbr,
			Description:    addDescription,
			Category:       addCategory,
			TargetPlatform: addPlatform,
			Status:         addStatus,
			RelativePath:   addPath,
		}
		c, err := client().Create(req)
		if err != nil {
			return err
		}
		fmt.Printf("Created course %d: %s (%s)\n", c.ID, c.Title, c.Slug)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVar(&addAbbr, "abbr", "", "Short abbreviation (required)")
	addCmd.Flags().StringVar(&addDescription, "description", "", "Description")
	addCmd.Flags().StringVar(&addCategory, "category", "", "Category")
	addCmd.Flags().StringVar(&addPlatform, "platform", "", "Target platform")
	addCmd.Flags().StringVar(&addStatus, "status", "", "Initial status")
	addCmd.Flags().StringVar(&addPath, "path", "", "Relative filesystem path")
	_ = addCmd.MarkFlagRequired("abbr")
}
