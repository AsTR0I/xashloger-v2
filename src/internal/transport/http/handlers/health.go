package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	logger *slog.Logger
}

func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{
		logger: logger,
	}
}

// регистрируем наше апи
func (h *HealthHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/health", h.getHealth)
}

func (h *HealthHandler) getHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
