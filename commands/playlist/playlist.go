// Package playlist provides the `studio playlist` subcommands.
package playlist

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

// Cmd is the `studio playlist` parent command — call Register to attach it.
var Cmd = &cobra.Command{
	Use:     "playlist",
	Short:   "Manage playlists",
	Aliases: []string{"playlists"},
}

// Register adds all playlist subcommands to parent.
func Register(parent *cobra.Command) {
	parent.AddCommand(Cmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(deleteCmd)
	Cmd.AddCommand(archiveCmd)
	Cmd.AddCommand(itemsCmd)
	Cmd.AddCommand(reorderCmd)
	Cmd.AddCommand(refreshCmd)
	Cmd.AddCommand(todoCmd)
	Cmd.AddCommand(importCmd)
	Cmd.AddCommand(exportCmd)
	Cmd.AddCommand(syncCmd)
	Cmd.AddCommand(initCmd)
	Cmd.AddCommand(playlistTodoistCmd)
}

func client() *services.PlaylistsClient {
	return services.NewPlaylistsClient(
		shared.ServiceURL("playlists"),
		shared.Org(),
	)
}

func mustPlaylistID(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: playlist ID required")
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid playlist ID %q\n", args[0])
		os.Exit(1)
	}
	return id
}
