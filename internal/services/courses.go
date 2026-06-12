package services

import (
	"fmt"
	"net/url"

	"github.com/jasongtaylor/studio-cli/internal/client"
)

// LessonAsset is a single asset row on a lesson.
type LessonAsset struct {
	ID        int    `json:"id"`
	LessonID  int    `json:"lesson_id"`
	AssetType string `json:"asset_type"`
	State     string `json:"state"`
	Notes     string `json:"notes"`
	UpdatedAt string `json:"updated_at"`
}

// Lesson is the full lesson record as returned by the API.
type Lesson struct {
	ID              int           `json:"id"`
	ChapterID       int           `json:"chapter_id"`
	Title           string        `json:"title"`
	ShortName       string        `json:"short_name"`
	Slug            string        `json:"slug"`
	LessonType      string        `json:"lesson_type"`
	Status          string        `json:"status"`
	Instructors     []any         `json:"instructors"`
	DurationSeconds *int          `json:"duration_seconds"`
	Position        int           `json:"position"`
	Path            string        `json:"path"`
	Assets          []LessonAsset `json:"assets"`
	CreatedAt       string        `json:"created_at"`
	UpdatedAt       string        `json:"updated_at"`
}

// Chapter is the full chapter record as returned by the API.
type Chapter struct {
	ID        int      `json:"id"`
	CourseID  int      `json:"course_id"`
	Title     string   `json:"title"`
	Slug      string   `json:"slug"`
	Position  int      `json:"position"`
	Path      string   `json:"path"`
	Lessons   []Lesson `json:"lessons"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Course is the full course record as returned by the API.
type Course struct {
	ID             int       `json:"id"`
	OrganizationID int       `json:"organization_id"`
	Title          string    `json:"title"`
	Abbreviation   string    `json:"abbreviation"`
	Slug           string    `json:"slug"`
	Description    string    `json:"description"`
	Category       string    `json:"category"`
	TargetPlatform string    `json:"target_platform"`
	Status         string    `json:"status"`
	Instructors    []any     `json:"instructors"`
	RelativePath   string    `json:"relative_path"`
	Extra          map[string]any `json:"extra"`
	Chapters       []Chapter `json:"chapters"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}

// CourseCreate is the request body for POST /courses/.
type CourseCreate struct {
	Title          string `json:"title"`
	Abbreviation   string `json:"abbreviation"`
	Description    string `json:"description,omitempty"`
	Category       string `json:"category,omitempty"`
	TargetPlatform string `json:"target_platform,omitempty"`
	Status         string `json:"status,omitempty"`
	RelativePath   string `json:"relative_path,omitempty"`
}

// CourseUpdate is the request body for PUT /courses/{id}.
type CourseUpdate struct {
	Title          string `json:"title,omitempty"`
	Description    string `json:"description,omitempty"`
	Category       string `json:"category,omitempty"`
	TargetPlatform string `json:"target_platform,omitempty"`
	Status         string `json:"status,omitempty"`
	RelativePath   string `json:"relative_path,omitempty"`
}

// CoursesClient is a typed client for the studio-courses API.
type CoursesClient struct {
	c *client.Client
}

// NewCoursesClient creates a client for the courses service.
func NewCoursesClient(baseURL, org string) *CoursesClient {
	return &CoursesClient{c: client.New("courses", baseURL, org)}
}

func (cc *CoursesClient) List(status, category, platform, q string) ([]Course, error) {
	params := url.Values{}
	if status != "" {
		params.Set("status", status)
	}
	if category != "" {
		params.Set("category", category)
	}
	if platform != "" {
		params.Set("platform", platform)
	}
	if q != "" {
		params.Set("q", q)
	}
	var courses []Course
	return courses, cc.c.Get("/courses/", params, &courses)
}

func (cc *CoursesClient) Get(id int) (*Course, error) {
	var c Course
	return &c, cc.c.Get(fmt.Sprintf("/courses/%d", id), nil, &c)
}

func (cc *CoursesClient) Create(req CourseCreate) (*Course, error) {
	var c Course
	return &c, cc.c.Post("/courses/", req, &c)
}

func (cc *CoursesClient) Update(id int, req CourseUpdate) (*Course, error) {
	var c Course
	return &c, cc.c.Put(fmt.Sprintf("/courses/%d", id), req, &c)
}

func (cc *CoursesClient) Delete(id int) error {
	return cc.c.Delete(fmt.Sprintf("/courses/%d", id))
}

func (cc *CoursesClient) Archive(id int) (*Course, error) {
	var c Course
	return &c, cc.c.Post(fmt.Sprintf("/courses/%d/archive", id), nil, &c)
}

func (cc *CoursesClient) Progress(id int) (map[string]any, error) {
	var result map[string]any
	return result, cc.c.Get(fmt.Sprintf("/courses/%d/progress", id), nil, &result)
}

func (cc *CoursesClient) Export(id int) (map[string]any, error) {
	var data map[string]any
	return data, cc.c.Get(fmt.Sprintf("/courses/%d/export", id), nil, &data)
}

func (cc *CoursesClient) Import(items []map[string]any) ([]map[string]any, error) {
	var results []map[string]any
	return results, cc.c.Post("/courses/import", items, &results)
}

func (cc *CoursesClient) ListTodos(courseID int) ([]Todo, error) {
	params := url.Values{}
	params.Set("entity_id", fmt.Sprintf("%d", courseID))
	var todos []Todo
	return todos, cc.c.Get("/todos/", params, &todos)
}

func (cc *CoursesClient) CreateTodo(courseID int, title string) (*Todo, error) {
	var t Todo
	return &t, cc.c.Post("/todos/", TodoCreate{EntityID: courseID, Title: title}, &t)
}

func (cc *CoursesClient) ToggleTodo(todoID int, done bool) (*Todo, error) {
	var t Todo
	return &t, cc.c.Put(fmt.Sprintf("/todos/%d", todoID), TodoUpdate{IsCompleted: &done}, &t)
}

func (cc *CoursesClient) DeleteTodo(todoID int) error {
	return cc.c.Delete(fmt.Sprintf("/todos/%d", todoID))
}

// Chapter-level calls

func (cc *CoursesClient) ListChapters(courseID int) ([]Chapter, error) {
	var chapters []Chapter
	return chapters, cc.c.Get(fmt.Sprintf("/courses/%d/chapters", courseID), nil, &chapters)
}

func (cc *CoursesClient) GetChapter(id int) (*Chapter, error) {
	var ch Chapter
	return &ch, cc.c.Get(fmt.Sprintf("/chapters/%d", id), nil, &ch)
}

// Lesson-level calls

func (cc *CoursesClient) ListLessons(chapterID int) ([]Lesson, error) {
	var lessons []Lesson
	return lessons, cc.c.Get(fmt.Sprintf("/chapters/%d/lessons", chapterID), nil, &lessons)
}

func (cc *CoursesClient) GetLesson(id int) (*Lesson, error) {
	var l Lesson
	return &l, cc.c.Get(fmt.Sprintf("/lessons/%d", id), nil, &l)
}

func (cc *CoursesClient) ListAssets(lessonID int) ([]LessonAsset, error) {
	var assets []LessonAsset
	return assets, cc.c.Get(fmt.Sprintf("/lessons/%d/assets", lessonID), nil, &assets)
}

func (cc *CoursesClient) UpdateAsset(lessonID int, assetType, state, notes string) (*LessonAsset, error) {
	var a LessonAsset
	body := map[string]any{"state": state}
	if notes != "" {
		body["notes"] = notes
	}
	return &a, cc.c.Put(fmt.Sprintf("/lessons/%d/assets/%s", lessonID, assetType), body, &a)
}

// LessonPatch is one entry in a bulk-update request.
type LessonPatch struct {
	ID              int    `json:"id"`
	Title           string `json:"title,omitempty"`
	Status          string `json:"status,omitempty"`
	LessonType      string `json:"lesson_type,omitempty"`
	DurationSeconds *int   `json:"duration_seconds,omitempty"`
}

func (cc *CoursesClient) CopyCourse(id int, title, abbreviation string) (map[string]any, error) {
	var result map[string]any
	body := map[string]any{"title": title, "abbreviation": abbreviation}
	return result, cc.c.Post(fmt.Sprintf("/courses/%d/copy", id), body, &result)
}

func (cc *CoursesClient) CopyChapter(id, targetCourseID int) (map[string]any, error) {
	var result map[string]any
	body := map[string]any{"course_id": targetCourseID}
	return result, cc.c.Post(fmt.Sprintf("/chapters/%d/copy", id), body, &result)
}

func (cc *CoursesClient) BulkUpdateLessons(courseID int, patches []LessonPatch) ([]map[string]any, error) {
	var results []map[string]any
	body := map[string]any{"updates": patches}
	return results, cc.c.Put(fmt.Sprintf("/courses/%d/lessons/bulk", courseID), body, &results)
}

func (cc *CoursesClient) BulkMoveLessons(courseID int, lessonIDs []int, targetChapterID int) ([]map[string]any, error) {
	var results []map[string]any
	body := map[string]any{"lesson_ids": lessonIDs, "chapter_id": targetChapterID}
	return results, cc.c.Post(fmt.Sprintf("/courses/%d/lessons/bulk-move", courseID), body, &results)
}
