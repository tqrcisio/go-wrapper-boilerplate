package config

import (
	"os"
	"strconv"
)

const (
	DefaultPort    = 7000
	DefaultBaseURL = "https://example.com" // CHANGEME: the upstream system's base URL
)

type Config struct {
	Port     int
	APIKey   string
	Upstream Upstream
}

// Upstream is the third-party system this wrapper talks to. Credentials never
// live in code: they come from the environment, written to .env by the deploy
// workflow from GitHub Secrets.
type Upstream struct {
	BaseURL  string
	Email    string
	Password string
}

func (u Upstream) Configured() bool {
	return u.Email != "" && u.Password != ""
}

func Load() Config {
	return Config{
		Port:   port(),
		APIKey: os.Getenv("API_KEY"),
		Upstream: Upstream{
			BaseURL:  baseURL(),
			Email:    os.Getenv("UPSTREAM_EMAIL"),
			Password: os.Getenv("UPSTREAM_PASSWORD"),
		},
	}
}

func port() int {
	n, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil || n <= 0 {
		return DefaultPort
	}
	return n
}

func baseURL() string {
	if v := os.Getenv("UPSTREAM_BASE_URL"); v != "" {
		return v
	}
	return DefaultBaseURL
}
