package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) listRecords(c *gin.Context) {
	if !s.ready(c) {
		return
	}
	records, err := s.upstream.Records(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"records": records})
}

func (s *Server) ready(c *gin.Context) bool {
	if s.upstream == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "upstream credentials not configured"})
		return false
	}
	return true
}
