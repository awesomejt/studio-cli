package playlist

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
		APIs:         map[string]string{"playlists": url},
	}
}

func stubPlaylists() []services.Playlist {
	return []services.Playlist{
		{ID: 1, Title: "Go Fundamentals", Slug: "go-fundamentals", Status: "planning", Visibility: "public"},
		{ID: 2, Title: "Python Deep Dive", Slug: "python-deep-dive", Status: "assembling", Visibility: "private"},
	}
}

func stubServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	hits := &[]string{}

	mux := http.NewServeMux()

	mux.HandleFunc("/playlists/", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(stubPlaylists())
		case http.MethodPost:
			var req services.PlaylistCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(services.Playlist{
				ID: 3, Title: req.Title, Slug: "new-playlist", Status: "planning",
			})
		}
	})

	mux.HandleFunc("/playlists/1", func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.Method+" "+r.URL.Path)
		json.NewEncoder(w).Encode(services.Playlist{
			ID: 1, Title: "Go Fundamentals", Slug: "go-fundamentals", Status: "planning",
		})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, hits
}

// ------------------------------------------------------------------
// list
// ------------------------------------------------------------------

func TestPlaylistListOutputsTable(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)
	listStatus = ""
	listVisibility = ""
	listQ = ""

	out := captureOutput(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Go Fundamentals") {
		t.Errorf("expected playlist title in output; got:\n%s", out)
	}
	if !strings.Contains(out, "Python Deep Dive") {
		t.Errorf("expected second playlist in output; got:\n%s", out)
	}
}

func TestPlaylistListStatusFilterPassedToAPI(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		json.NewEncoder(w).Encode([]services.Playlist{})
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = "planning"
	listVisibility = ""
	listQ = ""
	t.Cleanup(func() { listStatus = "" })

	captureOutput(t, func() {
		listCmd.RunE(listCmd, nil)
	})

	if !strings.Contains(capturedQuery, "status=planning") {
		t.Errorf("expected status=planning in query; got %q", capturedQuery)
	}
}

func TestPlaylistListVisibilityFilterPassedToAPI(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		json.NewEncoder(w).Encode([]services.Playlist{})
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = ""
	listVisibility = "private"
	listQ = ""
	t.Cleanup(func() { listVisibility = "" })

	captureOutput(t, func() {
		listCmd.RunE(listCmd, nil)
	})

	if !strings.Contains(capturedQuery, "visibility=private") {
		t.Errorf("expected visibility=private in query; got %q", capturedQuery)
	}
}

func TestPlaylistListServiceError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	setState(srv.URL)
	listStatus = ""
	listVisibility = ""
	listQ = ""

	err := listCmd.RunE(listCmd, nil)
	if err == nil {
		t.Error("expected error from 500 response, got nil")
	}
}

// ------------------------------------------------------------------
// add
// ------------------------------------------------------------------

func TestPlaylistAddPrintsConfirmation(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)

	out := captureOutput(t, func() {
		if err := addCmd.RunE(addCmd, []string{"My Series"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	if !strings.Contains(out, "Created playlist") {
		t.Errorf("expected confirmation; got: %s", out)
	}
	if !strings.Contains(out, "3") {
		t.Errorf("expected playlist ID in output; got: %s", out)
	}
}

// ------------------------------------------------------------------
// get — always outputs JSON (no --json flag on get)
// ------------------------------------------------------------------

func TestPlaylistGetOutputsJSON(t *testing.T) {
	srv, _ := stubServer(t)
	setState(srv.URL)

	out := captureOutput(t, func() {
		if err := getCmd.RunE(getCmd, []string{"1"}); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})

	var p services.Playlist
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("expected JSON output; got: %s", out)
	}
	if p.ID != 1 {
		t.Errorf("expected ID=1, got %d", p.ID)
	}
	if p.Title != "Go Fundamentals" {
		t.Errorf("expected title 'Go Fundamentals', got %q", p.Title)
	}
}
