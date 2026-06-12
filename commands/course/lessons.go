package course

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var lessonsCmd = &cobra.Command{
	Use:     "lessons <chapter-id>",
	Short:   "List lessons for a chapter",
	Aliases: []string{"lesson"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		chapterID := mustChapterID(args)
		lessons, err := client().ListLessons(chapterID)
		if err != nil {
			return err
		}
		if lessonsJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(lessons)
		}
		rows := make([][]string, len(lessons))
		for i, l := range lessons {
			dur := "-"
			if l.DurationSeconds != nil {
				dur = fmt.Sprintf("%ds", *l.DurationSeconds)
			}
			rows[i] = []string{
				fmt.Sprint(l.ID), fmt.Sprint(l.Position), l.Title, l.LessonType, l.Status, dur,
			}
		}
		output.Table([]string{"ID", "POS", "TITLE", "TYPE", "STATUS", "DURATION"}, rows)
		return nil
	},
}

var assetsCmd = &cobra.Command{
	Use:   "assets <lesson-id>",
	Short: "List assets for a lesson",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		lessonID := mustLessonID(args)
		assets, err := client().ListAssets(lessonID)
		if err != nil {
			return err
		}
		rows := make([][]string, len(assets))
		for i, a := range assets {
			rows[i] = []string{fmt.Sprint(a.ID), a.AssetType, a.State, a.Notes}
		}
		output.Table([]string{"ID", "TYPE", "STATE", "NOTES"}, rows)
		return nil
	},
}

var lessonsJSON bool

func init() {
	lessonsCmd.Flags().BoolVar(&lessonsJSON, "json", false, "Output as JSON")
}
