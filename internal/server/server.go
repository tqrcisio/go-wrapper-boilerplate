package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tqrcisio/go-wrapper-boilerplate/internal/config"
	"github.com/tqrcisio/go-wrapper-boilerplate/internal/upstream"
)

type Server struct {
	cfg      config.Config
	version  string
	upstream *upstream.Client
	http     *http.Server
}

func New(cfg config.Config, version string) *Server {
	s := &Server{cfg: cfg, version: version}
	if cfg.Upstream.Configured() {
		s.upstream = upstream.New(cfg.Upstream.BaseURL, cfg.Upstream.Email, cfg.Upstream.Password)
	}
	return s
}

func (s *Server) Start() error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", s.health)

	api := r.Group("/")
	api.Use(s.apiKey())
	api.GET("/records", s.listRecords)

	ln, err := net.Listen("tcp", addr(s.cfg.Port))
	if err != nil {
		return err
	}
	s.http = &http.Server{Handler: r}
	s.banner(ln.Addr().(*net.TCPAddr).Port)
	return s.http.Serve(ln)
}

func (s *Server) banner(port int) {
	base := fmt.Sprintf("http://localhost:%d", port)
	auth := "open, no API key"
	if s.cfg.APIKey != "" {
		auth = "X-API-Key required"
	}
	fmt.Printf("\nwrapper %s ready\n"+
		"  base      %s\n"+
		"  health    %s/health\n"+
		"  upstream  %s (configured: %t)\n"+
		"  auth      %s\n\n",
		s.version, base, base, s.cfg.Upstream.BaseURL, s.upstream != nil, auth)
}

func (s *Server) Stop() {
	if s.http == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.http.Shutdown(ctx)
}

// apiKey gates everything but /health. An empty API_KEY leaves the wrapper open,
// which is only acceptable behind a private network.
func (s *Server) apiKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.cfg.APIKey == "" {
			c.Next()
			return
		}
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key = c.Query("api_key")
		}
		if key != s.cfg.APIKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"version":  s.version,
		"upstream": s.upstream != nil,
	})
}

func addr(port int) string {
	if port == 0 {
		port = config.DefaultPort
	}
	return ":" + strconv.Itoa(port)
}
