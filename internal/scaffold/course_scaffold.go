package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jasongtaylor/studio-cli/internal/project"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

// CoursePlan describes all directory actions for a single course tree.
type CoursePlan struct {
	CourseDir string
	Chapters  []ChapterPlan
}

// ChapterPlan describes actions for one chapter and its lessons.
type ChapterPlan struct {
	Dir     string
	Lessons []LessonPlan
}

// LessonPlan describes the action for one lesson directory.
type LessonPlan struct {
	Dir string
}

// CourseResult reports what happened when applying one course sync.
type CourseResult struct {
	CourseDir    string
	Created      int // number of new dirs written
	Skipped      int // number already present
	Errors       []error
}

// BuildCoursePlan computes the full directory tree for a course without writing.
func BuildCoursePlan(root string, course *services.Course) CoursePlan {
	courseDir := filepath.Join(root, courseDirName(course))
	plan := CoursePlan{CourseDir: courseDir}
	for _, ch := range course.Chapters {
		chDir := filepath.Join(courseDir, chapterDirName(&ch))
		cp := ChapterPlan{Dir: chDir}
		for _, l := range ch.Lessons {
			lDir := filepath.Join(chDir, lessonDirName(&l))
			cp.Lessons = append(cp.Lessons, LessonPlan{Dir: lDir})
		}
		plan.Chapters = append(plan.Chapters, cp)
	}
	return plan
}

// ApplyCourse writes the full directory tree for a course.
// Existing project.yaml files are not overwritten.
func ApplyCourse(root, org string, course *services.Course) CourseResult {
	courseDir := filepath.Join(root, courseDirName(course))
	res := CourseResult{CourseDir: courseDir}

	created, err := ensureDir(courseDir, project.Config{
		Type:         "course",
		ID:           course.ID,
		Organization: org,
	})
	res.tally(created, err)

	for _, ch := range course.Chapters {
		chDir := filepath.Join(courseDir, chapterDirName(&ch))
		created, err := ensureDir(chDir, project.Config{
			Type:         "chapter",
			ID:           ch.ID,
			Organization: org,
		})
		res.tally(created, err)

		for _, l := range ch.Lessons {
			lDir := filepath.Join(chDir, lessonDirName(&l))
			created, err := ensureDir(lDir, project.Config{
				Type:         "lesson",
				ID:           l.ID,
				Organization: org,
			})
			res.tally(created, err)
		}
	}
	return res
}

func (r *CourseResult) tally(created bool, err error) {
	if err != nil {
		r.Errors = append(r.Errors, err)
	} else if created {
		r.Created++
	} else {
		r.Skipped++
	}
}

// ensureDir creates dir and writes project.yaml if not already present.
// Returns (true, nil) if project.yaml was newly written.
func ensureDir(dir string, cfg project.Config) (bool, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("mkdir %s: %w", dir, err)
	}
	pyPath := filepath.Join(dir, "project.yaml")
	if _, err := os.Stat(pyPath); os.IsNotExist(err) {
		if err := project.Write(dir, cfg); err != nil {
			return false, fmt.Errorf("writing project.yaml in %s: %w", dir, err)
		}
		return true, nil
	}
	return false, nil
}

// courseDirName returns the directory name for a course.
// Prefers relative_path; falls back to slug.
func courseDirName(c *services.Course) string {
	if c.RelativePath != "" {
		return c.RelativePath
	}
	return c.Slug
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9-]+`)

// chapterDirName returns "NN_slug" for the chapter's position and slug.
func chapterDirName(ch *services.Chapter) string {
	return fmt.Sprintf("%02d_%s", ch.Position, safeDirSlug(ch.Slug))
}

// lessonDirName returns "NN_slug" for the lesson's position and slug.
func lessonDirName(l *services.Lesson) string {
	return fmt.Sprintf("%02d_%s", l.Position, safeDirSlug(l.Slug))
}

// safeDirSlug lowercases and strips characters unsafe for directory names.
func safeDirSlug(s string) string {
	s = strings.ToLower(s)
	s = nonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}
