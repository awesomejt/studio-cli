package course

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/config"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var mu sync.Mutex

func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stdout
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func setState(url string) {
	shared.State.Cfg = config.Config{
		Organization: "default",
		APIs:         map[string]string{"courses": url},
	}
}

func stubCourses() []services.Course {
	return []services.Course{
		{ID: 1, Title: "Go for Beginners", Abbreviation: "GO-101", Slug: "go-for-beginners", Status: "drafting", Category: "backend"},
		{ID: 2, Title: "Advanced Python", Abbreviation: "PY-301", Slug: "advanced-python", Status: "published", Category: "backend"},
	}
}

func stubServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	hits := &[]string{}

	mux := http.NewServeMux()

	mux.HandleFunc("/courses/", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(stubCourses())
		case http.MethodPost:
			var req services.CourseCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(services.Course{
				ID: 3, Title: req.Title, Abbreviation: req.Abbreviation,
				Slug: "new-course", Status: "drafting",
			})
		}
	})

	mux.HandleFunc("/courses/1", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path)
		json.NewEncoder(w).Encode(services.Course{
			ID: 1, Title: "Go for Beginners", Abbreviation: "GO-101",
			Slug: "go-for-beginners", Status: "drafting", Category: "backend",
		})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, hits
}

// ------------------------------------------------------------------
// list
// ------------------------------------------------------------------

func TestCourseListOutputsTable(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	listStatus = ""
	listCategory = ""
	listPlatform = ""
	listQ = ""

	out := captureOutput(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Go for Beginners") {
		t.Errorf("expected course title in output; got:\n%s", out)
	}
	if !strings.Contains(out, "Advanced Python") {
		t.Errorf("expected second course in output; got:\n%s", out)
	}
}

func TestCourseListStatusFilterPassedToAPI(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		json.NewEncoder(w).Encode([]services.Course{})
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = "drafting"
	listCategory = ""
	listPlatform = ""
	listQ = ""
	t.Cleanup(func() { listStatus = "" })

	captureOutput(t, func() {
		listCmd.RunE(listCmd, nil)
	})

	if !strings.Contains(capturedQuery, "status=drafting") {
		t.Errorf("expected status=drafting in query; got %q", capturedQuery)
	}
}

func TestCourseListCategoryFilterPassedToAPI(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		json.NewEncoder(w).Encode([]services.Course{})
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = ""
	listCategory = "backend"
	listPlatform = ""
	listQ = ""
	t.Cleanup(func() { listCategory = "" })

	captureOutput(t, func() {
		listCmd.RunE(listCmd, nil)
	})

	if !strings.Contains(capturedQuery, "category=backend") {
		t.Errorf("expected category=backend in query; got %q", capturedQuery)
	}
}

func TestCourseListServiceError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = ""
	listCategory = ""
	listPlatform = ""
	listQ = ""

	err := listCmd.RunE(listCmd, nil)
	if err == nil {
		t.Error("expected error from 500 response, got nil")
	}
}

// ------------------------------------------------------------------
// add
// ------------------------------------------------------------------

func TestCourseAddPrintsConfirmation(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	addAbbr = "GO-101"
	addDescription = ""
	addCategory = ""
	addPlatform = ""
	addStatus = ""
	addPath = ""

	out := captureOutput(t, func() {
		if err := addCmd.RunE(addCmd, []string{"Go for Beginners"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Created course") {
		t.Errorf("expected confirmation; got: %s", out)
	}
	if !strings.Contains(out, "3") {
		t.Errorf("expected course ID in output; got: %s", out)
	}
}

func TestCourseAddSendsAbbreviation(t *testing.T) {
	var capturedBody services.CourseCreate
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&capturedBody)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(services.Course{ID: 4, Title: "My Course", Abbreviation: "MC-400", Slug: "my-course"})
	}))
	defer srv.Close()
	setState(srv.URL)
	addAbbr = "MC-400"
	addDescription = ""
	addCategory = ""
	addPlatform = ""
	addStatus = ""
	addPath = ""

	captureOutput(t, func() {
		addCmd.RunE(addCmd, []string{"My Course"})
	})

	if capturedBody.Abbreviation != "MC-400" {
		t.Errorf("expected abbreviation 'MC-400' in request body, got %q", capturedBody.Abbreviation)
	}
	if capturedBody.Title != "My Course" {
		t.Errorf("expected title 'My Course' in request body, got %q", capturedBody.Title)
	}
}

// ------------------------------------------------------------------
// get — always outputs JSON (no --json flag on get)
// ------------------------------------------------------------------

func TestCourseGetOutputsJSON(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)

	out := captureOutput(t, func() {
		if err := getCmd.RunE(getCmd, []string{"1"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	var c services.Course
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatalf("expected JSON output; got: %s", out)
	}
	if c.ID != 1 {
		t.Errorf("expected ID=1, got %d", c.ID)
	}
	if c.Abbreviation != "GO-101" {
		t.Errorf("expected abbreviation 'GO-101', got %q", c.Abbreviation)
	}
}
