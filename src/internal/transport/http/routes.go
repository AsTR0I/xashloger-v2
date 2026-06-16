package httptransport

import (
	"strings"

	"github.com/AsTR0I/xashloger-v2/internal/transport/http/middleware"
	"github.com/AsTR0I/xashloger-v2/internal/transport/http/static"
	"github.com/gin-gonic/gin"
)

func (s *Server) routes() {
	// static assets
	s.engine.StaticFS("/assets", static.AssetsFS())

	// API / backend routes
	s.publicRoutes()
	s.adminRoutes()

	// SPA fallback (ВАЖНО)
	s.engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// if path == "/" {
		// 	c.Redirect(302, "/players")
		// }
		// API
		if strings.HasPrefix(path, "/api/") {
			c.Status(404)
			return
		}

		// assets НЕЛЬЗЯ отдавать как index.html
		if strings.HasPrefix(path, "/assets/") {
			c.Status(404)
			return
		}

		c.Data(200, "text/html; charset=utf-8", static.IndexHTML())
	})
}
func (s *Server) publicRoutes() {
	api := s.engine.Group("/api/v1")
	api.GET("/players", s.publicHandler.ListPlayers)
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})
}

func (s *Server) adminRoutes() {
	admin := s.engine.Group("/admin/api/v1")

	admin.Use(
		middleware.IPWhitelist(s.cfg.AllowedIPv4),
	)

	// admin.GET("/health", s.adminHealth)

	// admin.GET("/players", s.adminPlayers)

	// admin.POST("/filters", s.createFilter)
	// admin.DELETE("/filters/:id", s.deleteFilter)

	// admin.POST("/blacklist", s.createBlacklist)
	// admin.DELETE("/blacklist/:id", s.deleteBlacklist)
}
