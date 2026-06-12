// Package course provides the `studio course` subcommands.
package course

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

// Cmd is the `studio course` parent command — call Register to attach it.
var Cmd = &cobra.Command{
	Use:     "course",
	Short:   "Manage courses",
	Aliases: []string{"courses"},
}

// Register adds all course subcommands to parent.
func Register(parent *cobra.Command) {
	parent.AddCommand(Cmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(deleteCmd)
	Cmd.AddCommand(archiveCmd)
	Cmd.AddCommand(progressCmd)
	Cmd.AddCommand(chaptersCmd)
	Cmd.AddCommand(lessonsCmd)
	Cmd.AddCommand(assetsCmd)
	Cmd.AddCommand(todoCmd)
	Cmd.AddCommand(importCmd)
	Cmd.AddCommand(exportCmd)
	Cmd.AddCommand(syncCmd)
	Cmd.AddCommand(bulkCmd)
	Cmd.AddCommand(initCmd)
	Cmd.AddCommand(courseTodoistCmd)
}

func client() *services.CoursesClient {
	return services.NewCoursesClient(
		shared.ServiceURL("courses"),
		shared.Org(),
	)
}

func mustID(args []string, label string) int {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: %s ID required\n", label)
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid %s ID %q\n", label, args[0])
		os.Exit(1)
	}
	return id
}

func mustCourseID(args []string) int  { return mustID(args, "course") }
func mustChapterID(args []string) int { return mustID(args, "chapter") }
func mustLessonID(args []string) int  { return mustID(args, "lesson") }
