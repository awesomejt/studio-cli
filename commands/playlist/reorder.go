package playlist

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var reorderCmd = &cobra.Command{
	Use:   "reorder <playlist-id> <item-id,...>",
	Short: "Reorder playlist items (provide ordered item IDs)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		pid := mustPlaylistID(args[:1])
		parts := strings.Split(args[1], ",")
		ids := make([]int, 0, len(parts))
		for _, p := range parts {
			id, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				return fmt.Errorf("invalid item ID %q", p)
			}
			ids = append(ids, id)
		}
		result, err := client().Reorder(pid, ids)
		if err != nil {
			return err
		}
		fmt.Printf("Reordered %v items\n", result["reordered"])
		return nil
	},
}

var refreshCmd = &cobra.Command{
	Use:   "refresh <playlist-id>",
	Short: "Refresh cached video snapshots for a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pid := mustPlaylistID(args)
		result, err := client().RefreshItems(pid)
		if err != nil {
			return err
		}
		fmt.Printf("Refreshed %v items\n", result["refreshed"])
		if items, ok := result["items"].([]any); ok {
			for _, raw := range items {
				if item, ok := raw.(map[string]any); ok {
					fmt.Printf("  item %v: %v\n", item["item_id"], item["status"])
				}
			}
		}
		return nil
	},
}
