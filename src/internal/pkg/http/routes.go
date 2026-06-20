package httptransport

import (
	"strings"

	"github.com/AsTR0I/xashloger-v2/internal/pkg/http/middleware"
	"github.com/AsTR0I/xashloger-v2/internal/pkg/http/static"
	"github.com/gin-gonic/gin"
)

func (s *Server) routes() {
	// static assets
	s.engine.StaticFS("/assets", static.AssetsFS())

	s.engine.Use(func(c *gin.Context) {
		c.Set("allowed_ips", s.cfg.AllowedIPv4)
		c.Next()
	})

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
	api.GET("/check-ip", s.publicHandler.CheckIp)
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})
}

func (s *Server) adminRoutes() {
	admin := s.engine.Group("/admin/api/v1")

	admin.Use(
		middleware.IPWhitelist(s.cfg.AllowedIPv4),
	)

	admin.GET("/events", s.privateHandler.ListEvents)
	admin.GET("/servers-select", s.privateHandler.SelectTrackingServers)
	admin.GET("/servers-statuses", s.privateHandler.ServersStatus)

	system := admin.Group("system")
	system.GET("mem-usage", s.privateHandler.MemoryUsage)
	system.GET("cpu-usage", s.privateHandler.CpuUsage)
}
