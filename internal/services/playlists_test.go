package services_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jasongtaylor/studio-cli/internal/services"
)

func stubPlaylistsServer(t *testing.T) (*httptest.Server, *services.PlaylistsClient) {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if got := r.URL.Query().Get("entity_id"); got != "7" {
				t.Errorf("entity_id query = %q, want 7", got)
			}
			json.NewEncoder(w).Encode([]services.Todo{
				{ID: 1, PlaylistID: 7, Title: "Check order"},
			})
			return
		}
		if r.Method == http.MethodPost {
			var req services.TodoCreate
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode todo create: %v", err)
			}
			if req.EntityID != 7 {
				t.Errorf("entity_id body = %d, want 7", req.EntityID)
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(services.Todo{
				ID: 2, PlaylistID: 7, Title: req.Title,
			})
			return
		}
	})

	mux.HandleFunc("/todos/2", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			json.NewEncoder(w).Encode(services.Todo{
				ID: 2, PlaylistID: 7, Title: "Check order", IsCompleted: true,
			})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	})

	srv := httptest.NewServer(mux)
	c := services.NewPlaylistsClient(srv.URL, "default")
	return srv, c
}

func TestPlaylistsListTodos(t *testing.T) {
	srv, c := stubPlaylistsServer(t)
	defer srv.Close()

	todos, err := c.ListTodos(7)
	if err != nil {
		t.Fatalf("ListTodos: %v", err)
	}
	if len(todos) != 1 || todos[0].PlaylistID != 7 {
		t.Errorf("unexpected todos: %v", todos)
	}
}

func TestPlaylistsCreateTodo(t *testing.T) {
	srv, c := stubPlaylistsServer(t)
	defer srv.Close()

	todo, err := c.CreateTodo(7, "Check order")
	if err != nil {
		t.Fatalf("CreateTodo: %v", err)
	}
	if todo.ID != 2 || todo.Title != "Check order" {
		t.Errorf("unexpected todo: %+v", todo)
	}
}

func TestPlaylistsToggleTodo(t *testing.T) {
	srv, c := stubPlaylistsServer(t)
	defer srv.Close()

	todo, err := c.ToggleTodo(2, true)
	if err != nil {
		t.Fatalf("ToggleTodo: %v", err)
	}
	if !todo.IsCompleted {
		t.Errorf("expected completed todo: %+v", todo)
	}
}

func TestPlaylistsDeleteTodo(t *testing.T) {
	srv, c := stubPlaylistsServer(t)
	defer srv.Close()

	if err := c.DeleteTodo(2); err != nil {
		t.Fatalf("DeleteTodo: %v", err)
	}
}
