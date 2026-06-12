package course

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var chaptersCmd = &cobra.Command{
	Use:     "chapters <course-id>",
	Short:   "List chapters for a course",
	Aliases: []string{"chapter"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		courseID := mustCourseID(args)
		chapters, err := client().ListChapters(courseID)
		if err != nil {
			return err
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(chapters)
		}
		rows := make([][]string, len(chapters))
		for i, ch := range chapters {
			rows[i] = []string{
				fmt.Sprint(ch.ID), fmt.Sprint(ch.Position), ch.Title, ch.Slug,
				fmt.Sprintf("%d lessons", len(ch.Lessons)),
			}
		}
		output.Table([]string{"ID", "POS", "TITLE", "SLUG", "LESSONS"}, rows)
		return nil
	},
}

var jsonOut bool

func init() {
	chaptersCmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
}
