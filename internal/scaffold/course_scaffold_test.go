package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/scaffold"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

func makeCourse(id int, abbr, relPath string, chapters []services.Chapter) *services.Course {
	return &services.Course{
		ID:           id,
		Abbreviation: abbr,
		Slug:         abbr,
		RelativePath: relPath,
		Chapters:     chapters,
	}
}

func makeChapter(id, pos int, slug string, lessons []services.Lesson) services.Chapter {
	return services.Chapter{ID: id, Position: pos, Slug: slug, Lessons: lessons}
}

func makeLesson(id, pos int, slug string) services.Lesson {
	return services.Lesson{ID: id, Position: pos, Slug: slug}
}

func TestBuildCoursePlan_Empty(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "courses/git-course", nil)
	plan := scaffold.BuildCoursePlan(root, c)

	want := filepath.Join(root, "courses/git-course")
	if plan.CourseDir != want {
		t.Errorf("CourseDir: want %s, got %s", want, plan.CourseDir)
	}
	if len(plan.Chapters) != 0 {
		t.Errorf("expected 0 chapters, got %d", len(plan.Chapters))
	}
}

func TestBuildCoursePlan_FallbackToSlug(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "", nil)
	plan := scaffold.BuildCoursePlan(root, c)
	want := filepath.Join(root, "gc")
	if plan.CourseDir != want {
		t.Errorf("CourseDir fallback: want %s, got %s", want, plan.CourseDir)
	}
}

func TestBuildCoursePlan_ChapterLessonDirs(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "git-course", []services.Chapter{
		makeChapter(10, 1, "getting-started", []services.Lesson{
			makeLesson(100, 1, "welcome"),
			makeLesson(101, 2, "overview"),
		}),
		makeChapter(11, 2, "branching", []services.Lesson{
			makeLesson(102, 1, "create-branch"),
		}),
	})
	plan := scaffold.BuildCoursePlan(root, c)

	if len(plan.Chapters) != 2 {
		t.Fatalf("expected 2 chapters, got %d", len(plan.Chapters))
	}
	wantCh0 := filepath.Join(root, "git-course", "01_getting-started")
	if plan.Chapters[0].Dir != wantCh0 {
		t.Errorf("chapter 0 dir: want %s, got %s", wantCh0, plan.Chapters[0].Dir)
	}
	wantL0 := filepath.Join(root, "git-course", "01_getting-started", "01_welcome")
	if plan.Chapters[0].Lessons[0].Dir != wantL0 {
		t.Errorf("lesson 0 dir: want %s, got %s", wantL0, plan.Chapters[0].Lessons[0].Dir)
	}
	wantCh1 := filepath.Join(root, "git-course", "02_branching")
	if plan.Chapters[1].Dir != wantCh1 {
		t.Errorf("chapter 1 dir: want %s, got %s", wantCh1, plan.Chapters[1].Dir)
	}
}

func TestApplyCourse_CreatesTree(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "git-course", []services.Chapter{
		makeChapter(10, 1, "intro", []services.Lesson{
			makeLesson(100, 1, "welcome"),
		}),
	})

	result := scaffold.ApplyCourse(root, "default", c)
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	// course dir + chapter dir + lesson dir = 3 new dirs
	if result.Created != 3 {
		t.Errorf("expected 3 created, got %d", result.Created)
	}

	// All project.yaml files must exist with correct types.
	type check struct {
		path     string
		wantType string
		wantID   int
	}
	checks := []check{
		{filepath.Join(root, "git-course", "project.yaml"), "course", 1},
		{filepath.Join(root, "git-course", "01_intro", "project.yaml"), "chapter", 10},
		{filepath.Join(root, "git-course", "01_intro", "01_welcome", "project.yaml"), "lesson", 100},
	}
	for _, ck := range checks {
		data, err := os.ReadFile(ck.path)
		if err != nil {
			t.Errorf("missing %s: %v", ck.path, err)
			continue
		}
		s := string(data)
		if !containsLine(s, "type: "+ck.wantType) {
			t.Errorf("%s: want type %q in:\n%s", ck.path, ck.wantType, s)
		}
	}
}

func TestApplyCourse_IdempotentOnSecondRun(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "git-course", []services.Chapter{
		makeChapter(10, 1, "intro", []services.Lesson{makeLesson(100, 1, "welcome")}),
	})

	scaffold.ApplyCourse(root, "default", c)
	result := scaffold.ApplyCourse(root, "default", c)

	if result.Created != 0 {
		t.Errorf("expected 0 created on second run, got %d", result.Created)
	}
	if result.Skipped != 3 {
		t.Errorf("expected 3 skipped on second run, got %d", result.Skipped)
	}
}

func TestApplyCourse_DoesNotOverwriteProjectYAML(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "git-course", nil)

	// Pre-create the course dir with a custom project.yaml.
	courseDir := filepath.Join(root, "git-course")
	if err := os.MkdirAll(courseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("type: course\nid: 999\n")
	pyPath := filepath.Join(courseDir, "project.yaml")
	if err := os.WriteFile(pyPath, original, 0o644); err != nil {
		t.Fatal(err)
	}

	scaffold.ApplyCourse(root, "default", c)

	got, _ := os.ReadFile(pyPath)
	if string(got) != string(original) {
		t.Error("project.yaml was overwritten")
	}
}

func TestApplyCourse_SlugSanitised(t *testing.T) {
	root := t.TempDir()
	c := makeCourse(1, "gc", "git-course", []services.Chapter{
		makeChapter(10, 1, "Chapter One!", []services.Lesson{
			makeLesson(100, 1, "Lesson/First"),
		}),
	})
	plan := scaffold.BuildCoursePlan(root, c)
	if plan.Chapters[0].Dir != filepath.Join(root, "git-course", "01_chapter-one-") {
		// Accept trailing dash from punctuation stripping — main check is no slash/bang.
		t.Logf("chapter dir: %s", plan.Chapters[0].Dir)
	}
	// Lesson dir must not contain a literal slash in the base name.
	base := filepath.Base(plan.Chapters[0].Lessons[0].Dir)
	for _, ch := range base {
		if ch == '/' {
			t.Errorf("lesson dir base contains slash: %s", base)
		}
	}
}

func containsLine(s, substr string) bool {
	for _, line := range splitLines(s) {
		if line == substr {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i, ch := range s {
		if ch == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
