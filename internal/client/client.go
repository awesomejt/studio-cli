// Package client provides a generic REST client that injects the X-Organization header.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client wraps http.Client with base URL, org header, and JSON helpers.
type Client struct {
	baseURL string
	service string
	org     string
	http    *http.Client
}

// New returns a Client scoped to baseURL and org.
func New(service, baseURL, org string) *Client {
	return &Client{
		baseURL: baseURL,
		service: service,
		org:     org,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// Get issues a GET request and decodes the JSON response into dest.
func (c *Client) Get(path string, query url.Values, dest any) error {
	u := c.url(path, query)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return c.wrap(err)
	}
	c.inject(req)
	return c.do(req, dest)
}

// Post issues a POST request with a JSON body and decodes the response into dest.
func (c *Client) Post(path string, body, dest any) error {
	return c.doJSON(http.MethodPost, path, body, dest)
}

// Put issues a PUT request with a JSON body and decodes the response into dest.
func (c *Client) Put(path string, body, dest any) error {
	return c.doJSON(http.MethodPut, path, body, dest)
}

// Delete issues a DELETE request; non-2xx responses are returned as errors.
func (c *Client) Delete(path string) error {
	u := c.url(path, nil)
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return c.wrap(err)
	}
	c.inject(req)
	return c.do(req, nil)
}

// ----- internals -----

func (c *Client) url(path string, query url.Values) string {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

func (c *Client) inject(req *http.Request) {
	req.Header.Set("X-Organization", c.org)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
}

func (c *Client) doJSON(method, path string, body, dest any) error {
	buf, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("serialising request body: %w", err)
	}
	u := c.url(path, nil)
	req, err := http.NewRequest(method, u, bytes.NewReader(buf))
	if err != nil {
		return c.wrap(err)
	}
	c.inject(req)
	return c.do(req, dest)
}

func (c *Client) do(req *http.Request, dest any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return c.wrap(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return &APIError{Service: c.service, URL: req.URL.String(), StatusCode: resp.StatusCode, Body: string(raw)}
	}
	if dest == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func (c *Client) wrap(err error) error {
	return fmt.Errorf("%s API (%s): %w", c.service, c.baseURL, err)
}

// APIError represents a non-2xx response from an API.
type APIError struct {
	Service    string
	URL        string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s API: HTTP %d: %s", e.Service, e.StatusCode, e.Body)
}

// IsNotFound reports whether the error is a 404.
func IsNotFound(err error) bool {
	if e, ok := err.(*APIError); ok {
		return e.StatusCode == http.StatusNotFound
	}
	return false
}
