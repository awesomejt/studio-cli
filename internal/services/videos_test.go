package services_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

func stubVideosServer(t *testing.T) (*httptest.Server, *services.VideosClient) {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/videos/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode([]services.Video{
				{ID: 1, Title: "Test Video", Slug: "test-video", Status: "planning"},
			})
			return
		}
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(services.Video{ID: 2, Title: "New Video", Slug: "new-video"})
		}
	})

	mux.HandleFunc("/videos/1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(services.Video{ID: 1, Title: "Test Video", Slug: "test-video", Status: "planning"})
		case http.MethodPut:
			json.NewEncoder(w).Encode(services.Video{ID: 1, Title: "Updated", Slug: "updated", Status: "scripting"})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	})

	mux.HandleFunc("/videos/1/assets", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]services.VideoAsset{
			{ID: 1, VideoID: 1, AssetType: "script", State: "in_progress"},
		})
	})

	srv := httptest.NewServer(mux)
	c := services.NewVideosClient(srv.URL, "default")
	return srv, c
}

func TestVideosList(t *testing.T) {
	srv, c := stubVideosServer(t)
	defer srv.Close()

	videos, err := c.List("", "", "")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(videos) != 1 || videos[0].ID != 1 {
		t.Errorf("unexpected videos: %v", videos)
	}
}

func TestVideosGet(t *testing.T) {
	srv, c := stubVideosServer(t)
	defer srv.Close()

	v, err := c.Get(1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if v.Slug != "test-video" {
		t.Errorf("unexpected slug: %q", v.Slug)
	}
}

func TestVideosCreate(t *testing.T) {
	srv, c := stubVideosServer(t)
	defer srv.Close()

	v, err := c.Create(services.VideoCreate{Title: "New Video"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if v.ID != 2 {
		t.Errorf("expected id=2, got %d", v.ID)
	}
}

func TestVideosDelete(t *testing.T) {
	srv, c := stubVideosServer(t)
	defer srv.Close()

	if err := c.Delete(1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestVideosListAssets(t *testing.T) {
	srv, c := stubVideosServer(t)
	defer srv.Close()

	assets, err := c.ListAssets(1)
	if err != nil {
		t.Fatalf("ListAssets: %v", err)
	}
	if len(assets) != 1 || assets[0].AssetType != "script" {
		t.Errorf("unexpected assets: %v", assets)
	}
}
