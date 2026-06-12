package playlist

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var todoCmd = &cobra.Command{
	Use:     "todo",
	Short:   "Manage to-do items for a playlist",
	Aliases: []string{"todos", "task", "tasks"},
}

var todoListCmd = &cobra.Command{
	Use:   "list <playlist-id>",
	Short: "List to-do items",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		todos, err := client().ListTodos(id)
		if err != nil {
			return err
		}
		rows := make([][]string, len(todos))
		for i, t := range todos {
			done := " "
			if t.IsCompleted {
				done = "✓"
			}
			rows[i] = []string{fmt.Sprintf("%d", t.ID), done, t.Title}
		}
		output.Table([]string{"ID", "DONE", "TITLE"}, rows)
		return nil
	},
}

var todoAddCmd = &cobra.Command{
	Use:   "add <playlist-id> <title>",
	Short: "Add a to-do item",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		title := args[1]
		t, err := client().CreateTodo(id, title)
		if err != nil {
			return err
		}
		fmt.Printf("Created todo #%d: %s\n", t.ID, t.Title)
		return nil
	},
}

var todoDoneCmd = &cobra.Command{
	Use:   "done <todo-id>",
	Short: "Mark a to-do item complete",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		todoID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid todo ID: %s", args[0])
		}
		done := true
		t, err := client().ToggleTodo(todoID, done)
		if err != nil {
			return err
		}
		fmt.Printf("Todo #%d marked done: %s\n", t.ID, t.Title)
		return nil
	},
}

var todoDeleteCmd = &cobra.Command{
	Use:   "delete <todo-id>",
	Short: "Delete a to-do item",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		todoID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid todo ID: %s", args[0])
		}
		if err := client().DeleteTodo(todoID); err != nil {
			return err
		}
		fmt.Printf("Deleted todo #%d\n", todoID)
		return nil
	},
}

func init() {
	todoCmd.AddCommand(todoListCmd)
	todoCmd.AddCommand(todoAddCmd)
	todoCmd.AddCommand(todoDoneCmd)
	todoCmd.AddCommand(todoDeleteCmd)
}
