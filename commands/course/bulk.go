package course

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

// bulkCmd is the `studio course bulk` parent.
var bulkCmd = &cobra.Command{
	Use:   "bulk",
	Short: "Bulk operations on courses, chapters, and lessons",
}

// ── copy-course ──────────────────────────────────────────────────────────────

var copyCourseTitle, copyCourseAbbr string

var copyCourseCmd = &cobra.Command{
	Use:   "copy-course <id>",
	Short: "Deep-copy a course with a new title and abbreviation",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustCourseID(args)
		result, err := client().CopyCourse(id, copyCourseTitle, copyCourseAbbr)
		if err != nil {
			return err
		}
		fmt.Printf("Copied to course %v: %v (%v)\n", result["id"], result["title"], result["abbreviation"])
		return nil
	},
}

// ── copy-chapter ─────────────────────────────────────────────────────────────

var copyChapterTargetCourse int

var copyChapterCmd = &cobra.Command{
	Use:   "copy-chapter <chapter-id>",
	Short: "Deep-copy a chapter (with lessons+assets) to a target course",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		chapterID := mustChapterID(args)
		result, err := client().CopyChapter(chapterID, copyChapterTargetCourse)
		if err != nil {
			return err
		}
		fmt.Printf("Copied chapter %v to course %v (position %v, %v lessons)\n",
			result["id"], result["course_id"], result["position"], result["lesson_count"])
		return nil
	},
}

// ── update-lessons ────────────────────────────────────────────────────────────

var updateLessonsFile string

var updateLessonsCmd = &cobra.Command{
	Use:   "update-lessons <course-id>",
	Short: "Batch-update lesson fields from a CSV or JSON file",
	Long: `Reads a CSV or JSON file with columns: id, title, status, lesson_type, duration_seconds.
Only provided columns are updated; empty cells are skipped.

CSV format (header row required):
  id,title,status,lesson_type,duration_seconds
  42,Introduction,,screen,
  43,Quiz 1,done,,`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		courseID := mustCourseID(args)

		patches, err := loadLessonPatches(updateLessonsFile)
		if err != nil {
			return err
		}
		if len(patches) == 0 {
			return fmt.Errorf("no lesson patches found in input")
		}

		results, err := client().BulkUpdateLessons(courseID, patches)
		if err != nil {
			return err
		}
		rows := make([][]string, len(results))
		for i, r := range results {
			rows[i] = []string{
				fmt.Sprint(r["id"]), fmt.Sprint(r["title"]),
				fmt.Sprint(r["status"]), fmt.Sprint(r["lesson_type"]),
			}
		}
		output.Table([]string{"ID", "TITLE", "STATUS", "TYPE"}, rows)
		return nil
	},
}

// ── move-lessons ─────────────────────────────────────────────────────────────

var moveLessonsTarget int
var moveLessonsIDs string

var moveLessonsCmd = &cobra.Command{
	Use:   "move-lessons <course-id>",
	Short: "Move a set of lessons to a different chapter",
	Long:  `--ids accepts comma-separated lesson IDs.  --chapter is the target chapter ID.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		courseID := mustCourseID(args)

		ids, err := parseIntList(moveLessonsIDs)
		if err != nil {
			return fmt.Errorf("parsing --ids: %w", err)
		}
		if len(ids) == 0 {
			return fmt.Errorf("--ids is required")
		}

		results, err := client().BulkMoveLessons(courseID, ids, moveLessonsTarget)
		if err != nil {
			return err
		}
		rows := make([][]string, len(results))
		for i, r := range results {
			rows[i] = []string{
				fmt.Sprint(r["id"]), fmt.Sprint(r["title"]),
				fmt.Sprint(r["chapter_id"]), fmt.Sprint(r["position"]),
			}
		}
		output.Table([]string{"ID", "TITLE", "CHAPTER", "POS"}, rows)
		return nil
	},
}

// ── helpers ──────────────────────────────────────────────────────────────────

func loadLessonPatches(path string) ([]services.LessonPatch, error) {
	var raw []byte
	var err error
	if path == "" || path == "-" {
		raw, err = os.ReadFile("/dev/stdin")
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	// Try JSON first.
	var patches []services.LessonPatch
	if err := json.Unmarshal(raw, &patches); err == nil {
		return patches, nil
	}

	// Fall back to CSV.
	r := csv.NewReader(strings.NewReader(string(raw)))
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parsing CSV: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have a header row and at least one data row")
	}

	header := records[0]
	colIdx := map[string]int{}
	for i, h := range header {
		colIdx[strings.TrimSpace(strings.ToLower(h))] = i
	}
	idCol, ok := colIdx["id"]
	if !ok {
		return nil, fmt.Errorf("CSV missing 'id' column")
	}

	for _, row := range records[1:] {
		cell := func(name string) string {
			i, found := colIdx[name]
			if !found || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		idStr := strings.TrimSpace(row[idCol])
		if idStr == "" {
			continue
		}
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, fmt.Errorf("invalid lesson id %q", idStr)
		}
		p := services.LessonPatch{ID: id}
		if v := cell("title"); v != "" {
			p.Title = v
		}
		if v := cell("status"); v != "" {
			p.Status = v
		}
		if v := cell("lesson_type"); v != "" {
			p.LessonType = v
		}
		if v := cell("duration_seconds"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid duration_seconds %q for lesson %d", v, id)
			}
			p.DurationSeconds = &n
		}
		patches = append(patches, p)
	}
	return patches, nil
}

func parseIntList(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid id %q", p)
		}
		ids = append(ids, n)
	}
	return ids, nil
}

func init() {
	bulkCmd.AddCommand(copyCourseCmd)
	bulkCmd.AddCommand(copyChapterCmd)
	bulkCmd.AddCommand(updateLessonsCmd)
	bulkCmd.AddCommand(moveLessonsCmd)

	copyCourseCmd.Flags().StringVar(&copyCourseTitle, "title", "", "New course title (required)")
	copyCourseCmd.Flags().StringVar(&copyCourseAbbr, "abbr", "", "New course abbreviation (required)")
	_ = copyCourseCmd.MarkFlagRequired("title")
	_ = copyCourseCmd.MarkFlagRequired("abbr")

	copyChapterCmd.Flags().IntVar(&copyChapterTargetCourse, "course", 0, "Target course ID (required)")
	_ = copyChapterCmd.MarkFlagRequired("course")

	updateLessonsCmd.Flags().StringVarP(&updateLessonsFile, "file", "f", "", "CSV or JSON file (- or empty = stdin)")

	moveLessonsCmd.Flags().StringVar(&moveLessonsIDs, "ids", "", "Comma-separated lesson IDs (required)")
	moveLessonsCmd.Flags().IntVar(&moveLessonsTarget, "chapter", 0, "Target chapter ID (required)")
	_ = moveLessonsCmd.MarkFlagRequired("chapter")
}
