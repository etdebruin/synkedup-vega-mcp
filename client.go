package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// APIClient wraps HTTP calls to the SynkedUp API with auth.
type APIClient struct {
	auth    *Auth
	baseURL string
	http    *http.Client
}

func NewAPIClient(auth *Auth, baseURL string) *APIClient {
	return &APIClient{
		auth:    auth,
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Get performs an authenticated GET request and returns the raw response body.
func (c *APIClient) Get(path string, params url.Values) ([]byte, error) {
	token, err := c.auth.Token()
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	reqURL := c.baseURL + path
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
