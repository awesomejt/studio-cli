package services

import (
	"fmt"
	"net/url"

	"github.com/jasongtaylor/studio-cli/internal/client"
)

// PlaylistItem is one item in a playlist as returned by the API.
type PlaylistItem struct {
	ID                    int    `json:"id"`
	PlaylistID            int    `json:"playlist_id"`
	Position              int    `json:"position"`
	VideoRefID            *int   `json:"video_ref_id"`
	CachedTitle           string `json:"cached_title"`
	CachedYouTubeVideoID  string `json:"cached_youtube_video_id"`
	CachedDurationSeconds *int   `json:"cached_duration_seconds"`
	CachedStatus          string `json:"cached_status"`
	Notes                 string `json:"notes"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
}

// Playlist is the full playlist record as returned by the API.
type Playlist struct {
	ID                int            `json:"id"`
	OrganizationID    int            `json:"organization_id"`
	Title             string         `json:"title"`
	Slug              string         `json:"slug"`
	Description       string         `json:"description"`
	Status            string         `json:"status"`
	Visibility        string         `json:"visibility"`
	YouTubePlaylistID string         `json:"youtube_playlist_id"`
	RelativePath      string         `json:"relative_path"`
	Extra             map[string]any `json:"extra"`
	Items             []PlaylistItem `json:"items"`
	CreatedAt         string         `json:"created_at"`
	UpdatedAt         string         `json:"updated_at"`
}

// PlaylistCreate is the request body for POST /playlists/.
type PlaylistCreate struct {
	Title             string         `json:"title"`
	Description       string         `json:"description,omitempty"`
	Status            string         `json:"status,omitempty"`
	Visibility        string         `json:"visibility,omitempty"`
	YouTubePlaylistID string         `json:"youtube_playlist_id,omitempty"`
	RelativePath      string         `json:"relative_path,omitempty"`
	Extra             map[string]any `json:"extra,omitempty"`
}

// PlaylistUpdate is the request body for PUT /playlists/{id}.
type PlaylistUpdate struct {
	Title             string         `json:"title,omitempty"`
	Description       string         `json:"description,omitempty"`
	Status            string         `json:"status,omitempty"`
	Visibility        string         `json:"visibility,omitempty"`
	YouTubePlaylistID string         `json:"youtube_playlist_id,omitempty"`
	RelativePath      string         `json:"relative_path,omitempty"`
	Extra             map[string]any `json:"extra,omitempty"`
}

// ItemAdd is the request body for POST /playlists/{id}/items.
type ItemAdd struct {
	VideoRefID *int   `json:"video_ref_id,omitempty"`
	Title      string `json:"title,omitempty"`
	Notes      string `json:"notes,omitempty"`
}

// ItemUpdate is the request body for PUT /playlists/{id}/items/{item_id}.
type ItemUpdate struct {
	VideoRefID *int   `json:"video_ref_id,omitempty"`
	Title      string `json:"title,omitempty"`
	Notes      string `json:"notes,omitempty"`
}

// PlaylistsClient is a typed client for the studio-playlists API.
type PlaylistsClient struct {
	c *client.Client
}

// NewPlaylistsClient creates a client for the playlists service.
func NewPlaylistsClient(baseURL, org string) *PlaylistsClient {
	return &PlaylistsClient{c: client.New("playlists", baseURL, org)}
}

func (pc *PlaylistsClient) List(status, visibility, q string) ([]Playlist, error) {
	params := url.Values{}
	if status != "" {
		params.Set("status", status)
	}
	if visibility != "" {
		params.Set("visibility", visibility)
	}
	if q != "" {
		params.Set("q", q)
	}
	var playlists []Playlist
	return playlists, pc.c.Get("/playlists/", params, &playlists)
}

func (pc *PlaylistsClient) Get(id int) (*Playlist, error) {
	var p Playlist
	return &p, pc.c.Get(fmt.Sprintf("/playlists/%d", id), nil, &p)
}

func (pc *PlaylistsClient) Create(req PlaylistCreate) (*Playlist, error) {
	var p Playlist
	return &p, pc.c.Post("/playlists/", req, &p)
}

func (pc *PlaylistsClient) Update(id int, req PlaylistUpdate) (*Playlist, error) {
	var p Playlist
	return &p, pc.c.Put(fmt.Sprintf("/playlists/%d", id), req, &p)
}

func (pc *PlaylistsClient) Delete(id int) error {
	return pc.c.Delete(fmt.Sprintf("/playlists/%d", id))
}

func (pc *PlaylistsClient) Archive(id int) (*Playlist, error) {
	var p Playlist
	return &p, pc.c.Post(fmt.Sprintf("/playlists/%d/archive", id), nil, &p)
}

func (pc *PlaylistsClient) ListItems(playlistID int) ([]PlaylistItem, error) {
	var items []PlaylistItem
	return items, pc.c.Get(fmt.Sprintf("/playlists/%d/items", playlistID), nil, &items)
}

func (pc *PlaylistsClient) AddItem(playlistID int, req ItemAdd) (*PlaylistItem, error) {
	var item PlaylistItem
	return &item, pc.c.Post(fmt.Sprintf("/playlists/%d/items", playlistID), req, &item)
}

func (pc *PlaylistsClient) UpdateItem(playlistID, itemID int, req ItemUpdate) (*PlaylistItem, error) {
	var item PlaylistItem
	return &item, pc.c.Put(
		fmt.Sprintf("/playlists/%d/items/%d", playlistID, itemID), req, &item,
	)
}

func (pc *PlaylistsClient) DeleteItem(playlistID, itemID int) error {
	return pc.c.Delete(fmt.Sprintf("/playlists/%d/items/%d", playlistID, itemID))
}

func (pc *PlaylistsClient) Reorder(playlistID int, ids []int) (map[string]any, error) {
	var result map[string]any
	return result, pc.c.Put(
		fmt.Sprintf("/playlists/%d/items/order", playlistID),
		map[string]any{"ids": ids},
		&result,
	)
}

func (pc *PlaylistsClient) RefreshItems(playlistID int) (map[string]any, error) {
	var result map[string]any
	return result, pc.c.Post(
		fmt.Sprintf("/playlists/%d/refresh-items", playlistID), nil, &result,
	)
}

func (pc *PlaylistsClient) Export(id int) (map[string]any, error) {
	var data map[string]any
	return data, pc.c.Get(fmt.Sprintf("/playlists/%d/export", id), nil, &data)
}

func (pc *PlaylistsClient) Import(items []map[string]any) ([]map[string]any, error) {
	var results []map[string]any
	return results, pc.c.Post("/playlists/import", items, &results)
}

func (pc *PlaylistsClient) ListTodos(playlistID int) ([]Todo, error) {
	params := url.Values{}
	params.Set("entity_id", fmt.Sprintf("%d", playlistID))
	var todos []Todo
	return todos, pc.c.Get("/todos/", params, &todos)
}

func (pc *PlaylistsClient) CreateTodo(playlistID int, title string) (*Todo, error) {
	var t Todo
	return &t, pc.c.Post("/todos/", TodoCreate{EntityID: playlistID, Title: title}, &t)
}

func (pc *PlaylistsClient) ToggleTodo(todoID int, done bool) (*Todo, error) {
	var t Todo
	return &t, pc.c.Put(fmt.Sprintf("/todos/%d", todoID), TodoUpdate{IsCompleted: &done}, &t)
}

func (pc *PlaylistsClient) DeleteTodo(todoID int) error {
	return pc.c.Delete(fmt.Sprintf("/todos/%d", todoID))
}
