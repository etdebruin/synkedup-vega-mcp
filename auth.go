package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Auth manages JWT authentication with the SynkedUp API.
type Auth struct {
	apiURL   string
	username string
	password string

	token     string
	expiresAt time.Time
	mu        sync.RWMutex
}

func NewAuth(apiURL, username, password string) *Auth {
	return &Auth{
		apiURL:   apiURL,
		username: username,
		password: password,
	}
}

// Login authenticates and caches the JWT token.
func (a *Auth) Login() error {
	body, err := json.Marshal(map[string]string{
		"username": a.username,
		"password": a.password,
	})
	if err != nil {
		return fmt.Errorf("marshal token request: %w", err)
	}

	resp, err := http.Post(a.apiURL+"/api/token", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token request failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("decode token response: %w", err)
	}

	a.mu.Lock()
	a.token = tokenResp.AccessToken
	a.expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	a.mu.Unlock()

	return nil
}

// Token returns a valid token, refreshing if needed.
func (a *Auth) Token() (string, error) {
	a.mu.RLock()
	token := a.token
	expiresAt := a.expiresAt
	a.mu.RUnlock()

	// Refresh if within 1 hour of expiry or no token
	if token == "" || time.Until(expiresAt) < time.Hour {
		if err := a.Login(); err != nil {
			return "", err
		}
		a.mu.RLock()
		token = a.token
		a.mu.RUnlock()
	}

	return token, nil
}
