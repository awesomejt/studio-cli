package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/client"
)

func stubServer(t *testing.T, handler http.Handler) (string, func()) {
	t.Helper()
	srv := httptest.NewServer(handler)
	return srv.URL, srv.Close
}

func TestGet(t *testing.T) {
	url, close := stubServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Organization") != "my-org" {
			t.Errorf("missing org header")
		}
		json.NewEncoder(w).Encode(map[string]string{"id": "1"})
	}))
	defer close()

	c := client.New("videos", url, "my-org")
	var dest map[string]string
	if err := c.Get("/videos/1", nil, &dest); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if dest["id"] != "1" {
		t.Errorf("unexpected response: %v", dest)
	}
}

func TestPost(t *testing.T) {
	url, close := stubServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]int{"id": 99})
	}))
	defer close()

	c := client.New("videos", url, "default")
	var dest map[string]int
	if err := c.Post("/videos/", map[string]string{"title": "Test"}, &dest); err != nil {
		t.Fatalf("Post: %v", err)
	}
	if dest["id"] != 99 {
		t.Errorf("unexpected id: %v", dest)
	}
}

func TestDelete204(t *testing.T) {
	url, close := stubServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer close()

	c := client.New("videos", url, "default")
	if err := c.Delete("/videos/1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	url, close := stubServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message": "not found"}`))
	}))
	defer close()

	c := client.New("videos", url, "default")
	err := c.Get("/videos/9999", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !client.IsNotFound(err) {
		t.Errorf("expected IsNotFound, got: %v", err)
	}
}
