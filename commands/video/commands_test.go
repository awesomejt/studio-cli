package video

// Command-level tests for `studio video` subcommands.
//
// These tests verify flag wiring, argument validation, and output shaping by
// executing RunE directly against an httptest stub server. stdout is captured
// via os.Pipe so we can assert on the printed output without needing a full
// cobra Execute() traversal.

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

// mu serialises tests that redirect os.Stdout.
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

// setState points the CLI at a stub server for the given service.
func setState(url string) {
	shared.State.Cfg = config.Config{
		Organization: "default",
		APIs:         map[string]string{"videos": url},
	}
}

// stubVideosServer returns a minimal stub that handles the endpoints used in tests.
func stubServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	hits := &[]string{}

	mux := http.NewServeMux()

	mux.HandleFunc("/videos/", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode([]services.Video{
				{ID: 1, Title: "Intro to Go", Slug: "intro-to-go", Status: "planning"},
				{ID: 2, Title: "Advanced Python", Slug: "advanced-python", Status: "scripting"},
			})
		case http.MethodPost:
			var req services.VideoCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(services.Video{
				ID: 3, Title: req.Title, Slug: "new-video", Status: "planning",
			})
		}
	})

	mux.HandleFunc("/videos/1", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(services.Video{
				ID: 1, Title: "Intro to Go", Slug: "intro-to-go", Status: "planning",
			})
		case http.MethodPut:
			var req services.VideoUpdate
			json.NewDecoder(r.Body).Decode(&req)
			title := "Intro to Go"
			if req.Title != "" {
				title = req.Title
			}
			json.NewEncoder(w).Encode(services.Video{
				ID: 1, Title: title, Slug: "intro-to-go", Status: "planning",
			})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, hits
}

// ------------------------------------------------------------------
// list
// ------------------------------------------------------------------

func TestVideoListOutputsTable(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	listStatus = ""
	listPlatform = ""
	listSearch = ""
	listJSON = false

	out := captureOutput(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Intro to Go") {
		t.Errorf("expected video title in output; got:\n%s", out)
	}
	if !strings.Contains(out, "Advanced Python") {
		t.Errorf("expected second video in output; got:\n%s", out)
	}
}

func TestVideoListFilterPassedToAPI(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		json.NewEncoder(w).Encode([]services.Video{})
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = "planning"
	listPlatform = ""
	listSearch = ""
	listJSON = false
	t.Cleanup(func() { listStatus = "" })

	captureOutput(t, func() {
		listCmd.RunE(listCmd, nil)
	})

	if !strings.Contains(capturedQuery, "status=planning") {
		t.Errorf("expected status=planning in query; got %q", capturedQuery)
	}
}

func TestVideoListJSONFlag(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	listStatus = ""
	listPlatform = ""
	listSearch = ""
	listJSON = true
	t.Cleanup(func() { listJSON = false })

	out := captureOutput(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	var videos []services.Video
	if err := json.Unmarshal([]byte(out), &videos); err != nil {
		t.Fatalf("expected JSON output, got: %s", out)
	}
	if len(videos) != 2 {
		t.Errorf("expected 2 videos in JSON, got %d", len(videos))
	}
}

func TestVideoListServiceError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = ""
	listPlatform = ""
	listSearch = ""
	listJSON = false

	err := listCmd.RunE(listCmd, nil)
	if err == nil {
		t.Error("expected error from 500 response, got nil")
	}
}

// ------------------------------------------------------------------
// add
// ------------------------------------------------------------------

func TestVideoAddPrintsConfirmation(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	addShortName = ""
	addVideoType = "other"
	addStatus = "planning"
	addPlatform = "youtube"
	addYouTubeID = ""
	addPath = ""
	addJSON = false

	out := captureOutput(t, func() {
		if err := addCmd.RunE(addCmd, []string{"My New Video"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Created video") {
		t.Errorf("expected confirmation; got: %s", out)
	}
	if !strings.Contains(out, "#3") {
		t.Errorf("expected video ID in output; got: %s", out)
	}
}

func TestVideoAddJSONFlag(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	addJSON = true
	t.Cleanup(func() { addJSON = false })

	out := captureOutput(t, func() {
		if err := addCmd.RunE(addCmd, []string{"JSON Video"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	var v services.Video
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("expected JSON output: %s", out)
	}
}

// ------------------------------------------------------------------
// get
// ------------------------------------------------------------------

func TestVideoGetOutputsDetails(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	getJSON = false

	out := captureOutput(t, func() {
		if err := getCmd.RunE(getCmd, []string{"1"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Intro to Go") {
		t.Errorf("expected video title in output; got: %s", out)
	}
}

func TestVideoGetJSONFlag(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	getJSON = true
	t.Cleanup(func() { getJSON = false })

	out := captureOutput(t, func() {
		if err := getCmd.RunE(getCmd, []string{"1"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	var v services.Video
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("expected JSON; got: %s", out)
	}
	if v.ID != 1 {
		t.Errorf("expected ID=1, got %d", v.ID)
	}
}

// ------------------------------------------------------------------
// update — uses cmd.Flags().Changed(), so we use Flags().Set()
// ------------------------------------------------------------------

func TestVideoUpdateSendsChangedFieldsOnly(t *testing.T) {
	var capturedBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			json.NewDecoder(r.Body).Decode(&capturedBody)
		}
		json.NewEncoder(w).Encode(services.Video{ID: 1, Title: "Renamed", Slug: "renamed"})
	}))
	defer srv.Close()
	setState(srv.URL)
	updateJSON = false
	t.Cleanup(func() {
		updateCmd.Flags().Set("title", "")
	})

	// Simulate --title flag being explicitly set
	updateCmd.Flags().Set("title", "Renamed")

	captureOutput(t, func() {
		if err := updateCmd.RunE(updateCmd, []string{"1"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if _, ok := capturedBody["title"]; !ok {
		t.Error("expected 'title' in request body")
	}
	// platform was not set — should not appear in the body
	if _, ok := capturedBody["target_platform"]; ok {
		t.Error("unexpected 'target_platform' in request body (flag not set)")
	}
}
