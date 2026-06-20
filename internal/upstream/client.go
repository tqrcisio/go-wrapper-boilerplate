// Package upstream wraps the third-party system's internal API: the same
// endpoints its SPA calls, with no public contract. The client mints a token
// from the login endpoint, caches it until it expires, and relogs once on a
// 401. Wire the reverse-engineered login and data calls into loginLocked and
// the fetch methods; the auth plumbing around them stays as is.
package upstream

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Client struct {
	baseURL string
	email   string
	pass    string
	http    *http.Client

	mu     sync.Mutex
	token  string
	expiry time.Time
}

func New(baseURL, email, password string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		email:   email,
		pass:    password,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// session returns a valid token, logging in when the cached one is missing or
// within a minute of expiring.
func (c *Client) session(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expiry.Add(-time.Minute)) {
		return c.token, nil
	}
	if err := c.loginLocked(ctx); err != nil {
		return "", err
	}
	return c.token, nil
}

type loginResponse struct {
	AccessToken string `json:"accessToken"` // CHANGEME: match the upstream login response
}

func (c *Client) loginLocked(ctx context.Context) error {
	if c.email == "" || c.pass == "" {
		return fmt.Errorf("upstream: missing credentials")
	}

	// CHANGEME: replace with the login request you captured. Match the path,
	// body shape, and content type the SPA sends.
	body, _ := json.Marshal(map[string]any{"email": c.email, "password": c.pass})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/login", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream: login %d", resp.StatusCode)
	}

	var lr loginResponse
	if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
		return err
	}
	if lr.AccessToken == "" {
		return fmt.Errorf("upstream: login rejected")
	}

	exp, err := jwtExpiry(lr.AccessToken)
	if err != nil {
		// Not a JWT, or no exp claim: fall back to a conservative TTL so the
		// client still relogs before the token silently goes stale.
		exp = time.Now().Add(30 * time.Minute)
	}
	c.token = lr.AccessToken
	c.expiry = exp
	return nil
}

// jwtExpiry reads the exp claim from a JWT without verifying the signature; the
// upstream server is the only one that signs and checks it.
func jwtExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("not a jwt")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, err
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil || claims.Exp == 0 {
		return time.Time{}, fmt.Errorf("no exp claim")
	}
	return time.Unix(claims.Exp, 0), nil
}

// authed sends an authenticated request, relogging once on a 401.
func (c *Client) authed(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	send := func() (*http.Response, error) {
		token, err := c.session(ctx)
		if err != nil {
			return nil, err
		}
		var rdr io.Reader
		if body != nil {
			rdr = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		return c.http.Do(req)
	}

	resp, err := send()
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		c.invalidate()
		if resp, err = send(); err != nil {
			return nil, err
		}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream: %s %s -> %d", method, path, resp.StatusCode)
	}
	return data, nil
}

func (c *Client) invalidate() {
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
}

// Records is the example read call. Replace the path and decoding with the
// endpoint you reverse-engineered; keep going through authed so every call
// inherits the token caching and relogin.
func (c *Client) Records(ctx context.Context) ([]Record, error) {
	data, err := c.authed(ctx, http.MethodGet, "/records", nil)
	if err != nil {
		return nil, err
	}
	var wrap struct {
		Data []Record `json:"data"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return nil, fmt.Errorf("upstream: decode records: %w", err)
	}
	return wrap.Data, nil
}
