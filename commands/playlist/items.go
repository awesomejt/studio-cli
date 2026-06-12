package playlist

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var itemsCmd = &cobra.Command{
	Use:     "items <playlist-id>",
	Short:   "Manage playlist items",
	Aliases: []string{"item"},
}

var itemsListCmd = &cobra.Command{
	Use:   "list <playlist-id>",
	Short: "List items in a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		items, err := client().ListItems(id)
		if err != nil {
			return err
		}
		rows := make([][]string, len(items))
		for i, item := range items {
			ref := ""
			if item.VideoRefID != nil {
				ref = fmt.Sprint(*item.VideoRefID)
			}
			rows[i] = []string{
				fmt.Sprint(item.ID), fmt.Sprint(item.Position), item.CachedTitle, ref,
			}
		}
		output.Table([]string{"ID", "POS", "TITLE", "VIDEO_ID"}, rows)
		return nil
	},
}

var addVideoID int
var addItemTitle, addItemNotes string

var itemsAddCmd = &cobra.Command{
	Use:   "add <playlist-id>",
	Short: "Add an item (--video for linked, --title for placeholder)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		req := services.ItemAdd{Title: addItemTitle, Notes: addItemNotes}
		if addVideoID > 0 {
			req.VideoRefID = &addVideoID
		}
		item, err := client().AddItem(id, req)
		if err != nil {
			return err
		}
		fmt.Printf("Added item %d at position %d: %s\n", item.ID, item.Position, item.CachedTitle)
		return nil
	},
}

var itemsDeleteCmd = &cobra.Command{
	Use:   "delete <playlist-id> <item-id>",
	Short: "Remove an item from a playlist",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		pid := mustPlaylistID(args[:1])
		itemID, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid item ID %q", args[1])
		}
		if err := client().DeleteItem(pid, itemID); err != nil {
			return err
		}
		fmt.Printf("Removed item %d from playlist %d\n", itemID, pid)
		return nil
	},
}

func init() {
	itemsCmd.AddCommand(itemsListCmd)
	itemsCmd.AddCommand(itemsAddCmd)
	itemsCmd.AddCommand(itemsDeleteCmd)

	itemsAddCmd.Flags().IntVar(&addVideoID, "video", 0, "Video ID to link (omit for placeholder)")
	itemsAddCmd.Flags().StringVar(&addItemTitle, "title", "", "Title (required for placeholders)")
	itemsAddCmd.Flags().StringVar(&addItemNotes, "notes", "", "Notes")
}
