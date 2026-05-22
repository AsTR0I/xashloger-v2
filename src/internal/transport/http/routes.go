package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/http/handlers"
)

func (s *Server) routes() {
	api := s.engine.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	handlers.NewPoliciesHandler(s.logger, s.state).Register(api)
}
