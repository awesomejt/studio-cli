package course

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/scaffold"
)

var syncDryRun bool
var syncRoot string
var syncCourseID int

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync local course directory tree from the API",
	Long: `Fetch one or all courses and create the local NN_chapter/NN_lesson
directory structure under --root.  Each level gets a project.yaml with
the resource type, ID and organization.

Use --course to sync a single course; omit to sync all courses.
Use --dry-run to preview without writing anything.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		root := syncRoot
		if root == "" {
			cfg := shared.Cfg()
			root = cfg.Roots["courses"]
		}
		if root == "" {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			root = dir
		}

		svc := client()

		var courseIDs []int
		if syncCourseID != 0 {
			courseIDs = []int{syncCourseID}
		} else {
			list, err := svc.List("", "", "", "")
			if err != nil {
				return err
			}
			for _, c := range list {
				courseIDs = append(courseIDs, c.ID)
			}
		}

		if syncDryRun {
			var rows [][]string
			for _, id := range courseIDs {
				c, err := svc.Get(id)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: could not fetch course %d: %v\n", id, err)
					continue
				}
				plan := scaffold.BuildCoursePlan(root, c)
				rows = append(rows, []string{fmt.Sprint(c.ID), c.Abbreviation, plan.CourseDir, "course"})
				for ci, cp := range plan.Chapters {
					rows = append(rows, []string{"", fmt.Sprintf("  ch%d", ci+1), cp.Dir, "chapter"})
					for li, lp := range cp.Lessons {
						rows = append(rows, []string{"", fmt.Sprintf("    l%d", li+1), lp.Dir, "lesson"})
					}
				}
			}
			output.Table([]string{"ID", "REF", "PATH", "TYPE"}, rows)
			return nil
		}

		var rows [][]string
		for _, id := range courseIDs {
			c, err := svc.Get(id)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: could not fetch course %d: %v\n", id, err)
				continue
			}
			result := scaffold.ApplyCourse(root, shared.Org(), c)
			status := fmt.Sprintf("+%d ~%d", result.Created, result.Skipped)
			if len(result.Errors) > 0 {
				status += fmt.Sprintf(" !%d", len(result.Errors))
				for _, e := range result.Errors {
					fmt.Fprintf(os.Stderr, "error: %v\n", e)
				}
			}
			rows = append(rows, []string{fmt.Sprint(c.ID), c.Abbreviation, result.CourseDir, status})
		}
		output.Table([]string{"ID", "ABBR", "PATH", "STATUS"}, rows)
		return nil
	},
}

func init() {
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", false, "Show what would be created without writing")
	syncCmd.Flags().StringVar(&syncRoot, "root", "", "Root directory (default: courses root from config)")
	syncCmd.Flags().IntVar(&syncCourseID, "course", 0, "Sync only this course ID")
}
