package course

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

var upTitle, upDescription, upCategory, upPlatform, upStatus, upPath string

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update course fields",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustCourseID(args)
		req := services.CourseUpdate{
			Title:          upTitle,
			Description:    upDescription,
			Category:       upCategory,
			TargetPlatform: upPlatform,
			Status:         upStatus,
			RelativePath:   upPath,
		}
		c, err := client().Update(id, req)
		if err != nil {
			return err
		}
		fmt.Printf("Updated course %d: %s (%s)\n", c.ID, c.Title, c.Status)
		return nil
	},
}

var archiveCmd = &cobra.Command{
	Use:   "archive <id>",
	Short: "Archive a course",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustCourseID(args)
		c, err := client().Archive(id)
		if err != nil {
			return err
		}
		fmt.Printf("Archived course %d: %s\n", c.ID, c.Title)
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a course",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustCourseID(args)
		if err := client().Delete(id); err != nil {
			return err
		}
		fmt.Printf("Deleted course %d\n", id)
		return nil
	},
}

func init() {
	updateCmd.Flags().StringVar(&upTitle, "title", "", "New title")
	updateCmd.Flags().StringVar(&upDescription, "description", "", "New description")
	updateCmd.Flags().StringVar(&upCategory, "category", "", "New category")
	updateCmd.Flags().StringVar(&upPlatform, "platform", "", "New target platform")
	updateCmd.Flags().StringVar(&upStatus, "status", "", "New status")
	updateCmd.Flags().StringVar(&upPath, "path", "", "New relative path")
}
