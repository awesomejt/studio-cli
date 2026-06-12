// Package video provides the `studio video` subcommands.
package video

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

// Cmd is the `studio video` parent command — call Register to attach it.
var Cmd = &cobra.Command{
	Use:   "video",
	Short: "Manage videos",
	Aliases: []string{"videos"},
}

// Register adds all video subcommands to parent.
func Register(parent *cobra.Command) {
	parent.AddCommand(Cmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(deleteCmd)
	Cmd.AddCommand(statusCmd)
	Cmd.AddCommand(archiveCmd)
	Cmd.AddCommand(assetsCmd)
	Cmd.AddCommand(todoCmd)
	Cmd.AddCommand(importCmd)
	Cmd.AddCommand(exportCmd)
	Cmd.AddCommand(syncCmd)
	Cmd.AddCommand(videoTodoistCmd)
}

// client returns a configured VideosClient for the current command invocation.
func client() *services.VideosClient {
	cfg := shared.Cfg()
	return services.NewVideosClient(
		shared.ServiceURL("videos"),
		cfg.Organization,
	)
}

func mustVideoID(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: video ID required")
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid video ID %q\n", args[0])
		os.Exit(1)
	}
	return id
}
