package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) routes() {
	api := s.engine.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})
}
