// Package services provides typed API clients for each studio service.
package services

import (
	"fmt"
	"net/url"

	"github.com/jasongtaylor/studio-cli/internal/client"
)

// VideoAsset represents a single production asset on a video.
type VideoAsset struct {
	ID        int    `json:"id"`
	VideoID   int    `json:"video_id"`
	AssetType string `json:"asset_type"`
	State     string `json:"state"`
	Notes     string `json:"notes"`
	UpdatedAt string `json:"updated_at"`
}

// Video is the full video record as returned by the API.
type Video struct {
	ID              int            `json:"id"`
	OrganizationID  int            `json:"organization_id"`
	Title           string         `json:"title"`
	ShortName       string         `json:"short_name"`
	Slug            string         `json:"slug"`
	Description     string         `json:"description"`
	VideoType       string         `json:"video_type"`
	Status          string         `json:"status"`
	Instructors     []any          `json:"instructors"`
	Tags            []string       `json:"tags"`
	TargetPlatform  string         `json:"target_platform"`
	YouTubeVideoID  string         `json:"youtube_video_id"`
	DurationSeconds *int           `json:"duration_seconds"`
	RelativePath    string         `json:"relative_path"`
	PublishedAt     string         `json:"published_at"`
	Extra           map[string]any `json:"extra"`
	Assets          []VideoAsset   `json:"assets"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}

// VideoCreate is the request body for POST /videos/.
type VideoCreate struct {
	Title          string   `json:"title"`
	ShortName      string   `json:"short_name,omitempty"`
	Description    string   `json:"description,omitempty"`
	VideoType      string   `json:"video_type,omitempty"`
	Status         string   `json:"status,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	TargetPlatform string   `json:"target_platform,omitempty"`
	YouTubeVideoID string   `json:"youtube_video_id,omitempty"`
	RelativePath   string   `json:"relative_path,omitempty"`
}

// VideoUpdate is the request body for PUT /videos/{id}.
type VideoUpdate struct {
	Title           string   `json:"title,omitempty"`
	ShortName       string   `json:"short_name,omitempty"`
	Description     string   `json:"description,omitempty"`
	VideoType       string   `json:"video_type,omitempty"`
	Status          string   `json:"status,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	TargetPlatform  string   `json:"target_platform,omitempty"`
	YouTubeVideoID  string   `json:"youtube_video_id,omitempty"`
	DurationSeconds *int     `json:"duration_seconds,omitempty"`
	RelativePath    string   `json:"relative_path,omitempty"`
}

// AssetUpdate is the request body for PUT /videos/{id}/assets/{type}.
type AssetUpdate struct {
	State string `json:"state"`
	Notes string `json:"notes,omitempty"`
}

// TodoCreate is the request body for POST /todos/.
type TodoCreate struct {
	EntityID int    `json:"entity_id"`
	Title    string `json:"title"`
}

// TodoUpdate is the request body for PUT /todos/{id}.
type TodoUpdate struct {
	Title       string `json:"title,omitempty"`
	IsCompleted *bool  `json:"is_completed,omitempty"`
}

// Todo is a to-do item as returned by the API.
type Todo struct {
	ID          int    `json:"id"`
	VideoID     int    `json:"video_id"`
	PlaylistID  int    `json:"playlist_id"`
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// VideosClient is a typed client for the studio-videos API.
type VideosClient struct {
	c *client.Client
}

// NewVideosClient creates a client for the videos service.
func NewVideosClient(baseURL, org string) *VideosClient {
	return &VideosClient{c: client.New("videos", baseURL, org)}
}

func (vc *VideosClient) List(status, platform, q string) ([]Video, error) {
	params := url.Values{}
	if status != "" {
		params.Set("status", status)
	}
	if platform != "" {
		params.Set("platform", platform)
	}
	if q != "" {
		params.Set("q", q)
	}
	var videos []Video
	return videos, vc.c.Get("/videos/", params, &videos)
}

func (vc *VideosClient) Get(id int) (*Video, error) {
	var v Video
	return &v, vc.c.Get(fmt.Sprintf("/videos/%d", id), nil, &v)
}

func (vc *VideosClient) Create(req VideoCreate) (*Video, error) {
	var v Video
	return &v, vc.c.Post("/videos/", req, &v)
}

func (vc *VideosClient) Update(id int, req VideoUpdate) (*Video, error) {
	var v Video
	return &v, vc.c.Put(fmt.Sprintf("/videos/%d", id), req, &v)
}

func (vc *VideosClient) Delete(id int) error {
	return vc.c.Delete(fmt.Sprintf("/videos/%d", id))
}

func (vc *VideosClient) Archive(id int) (*Video, error) {
	var v Video
	return &v, vc.c.Post(fmt.Sprintf("/videos/%d/archive", id), nil, &v)
}

func (vc *VideosClient) ListAssets(videoID int) ([]VideoAsset, error) {
	var assets []VideoAsset
	return assets, vc.c.Get(fmt.Sprintf("/videos/%d/assets", videoID), nil, &assets)
}

func (vc *VideosClient) UpdateAsset(videoID int, assetType string, req AssetUpdate) (*VideoAsset, error) {
	var a VideoAsset
	return &a, vc.c.Put(fmt.Sprintf("/videos/%d/assets/%s", videoID, assetType), req, &a)
}

func (vc *VideosClient) Export(id int) (map[string]any, error) {
	var data map[string]any
	return data, vc.c.Get(fmt.Sprintf("/videos/%d/export", id), nil, &data)
}

func (vc *VideosClient) Import(items []map[string]any) ([]map[string]any, error) {
	var results []map[string]any
	return results, vc.c.Post("/videos/import", items, &results)
}

func (vc *VideosClient) ListTodos(videoID int) ([]Todo, error) {
	params := url.Values{}
	params.Set("entity_id", fmt.Sprintf("%d", videoID))
	var todos []Todo
	return todos, vc.c.Get("/todos/", params, &todos)
}

func (vc *VideosClient) CreateTodo(videoID int, title string) (*Todo, error) {
	var t Todo
	return &t, vc.c.Post("/todos/", TodoCreate{EntityID: videoID, Title: title}, &t)
}

func (vc *VideosClient) ToggleTodo(todoID int, done bool) (*Todo, error) {
	var t Todo
	return &t, vc.c.Put(fmt.Sprintf("/todos/%d", todoID), TodoUpdate{IsCompleted: &done}, &t)
}

func (vc *VideosClient) DeleteTodo(todoID int) error {
	return vc.c.Delete(fmt.Sprintf("/todos/%d", todoID))
}
