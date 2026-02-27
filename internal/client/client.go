package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client is an HTTP client for the libre-graph API.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	authHeader string
}

// NewClient creates a new API client.
// Pass either a non-empty token (bearer auth) or username+password (basic auth).
func NewClient(baseURL, token, username, password string, skipTLS bool) *Client {
	transport := http.DefaultTransport
	if skipTLS {
		transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		}
	}

	c := &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{Transport: transport},
	}

	if token != "" {
		c.authHeader = "Bearer " + token
	} else if username != "" {
		req, _ := http.NewRequest("GET", "", nil)
		req.SetBasicAuth(username, password)
		c.authHeader = req.Header.Get("Authorization")
	}

	return c
}

// Do performs an HTTP request and returns the response body.
func (c *Client) Do(method, path string, query url.Values, body interface{}) ([]byte, int, error) {
	fullURL := c.BaseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.authHeader != "" {
		req.Header.Set("Authorization", c.authHeader)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

// DoRaw performs an HTTP request and returns raw bytes (for binary responses like photos).
func (c *Client) DoRaw(method, path string) ([]byte, string, int, error) {
	fullURL := c.BaseURL + path

	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		return nil, "", 0, fmt.Errorf("create request: %w", err)
	}

	if c.authHeader != "" {
		req.Header.Set("Authorization", c.authHeader)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, "", 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", resp.StatusCode, fmt.Errorf("read response body: %w", err)
	}

	return data, resp.Header.Get("Content-Type"), resp.StatusCode, nil
}
