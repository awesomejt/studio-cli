package video

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deleteForce bool

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a video (must not be published)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		if err := client().Delete(id); err != nil {
			return err
		}
		fmt.Printf("Deleted video #%d\n", id)
		return nil
	},
}

var archiveCmd = &cobra.Command{
	Use:   "archive <id>",
	Short: "Archive a video",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		v, err := client().Archive(id)
		if err != nil {
			return err
		}
		fmt.Printf("Archived video #%d: %s\n", v.ID, v.Title)
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip confirmation (reserved for future use)")
}
