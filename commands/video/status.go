package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

var statusCmd = &cobra.Command{
	Use:   "status <id> <status>",
	Short: "Set video status (shortcut for `update --status`)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		status := args[1]
		v, err := client().Update(id, services.VideoUpdate{Status: status})
		if err != nil {
			return err
		}
		fmt.Printf("Video #%d status → %s\n", v.ID, v.Status)
		return nil
	},
}
