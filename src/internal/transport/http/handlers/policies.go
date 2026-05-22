package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/state"
)

type PoliciesHandler struct {
	logger  *slog.Logger
	service *state.AppState
}

type Response[T any] struct {
	Status string `json:"status"`
	Data   T      `json:"data,omitempty"`
	Meta   *Meta  `json:"meta,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Meta struct {
	Total int `json:"total,omitempty"`
}

func NewPoliciesHandler(logger *slog.Logger, service *state.AppState) *PoliciesHandler {
	return &PoliciesHandler{
		logger:  logger,
		service: service,
	}
}

// регистрируем наше апи
func (h *PoliciesHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/policies", h.getPolicies)
	rg.GET("/policies/:id", h.showPolicies)
}

func (h *PoliciesHandler) getPolicies(c *gin.Context) {
	policies := h.service.Policies.List()

	c.JSON(http.StatusOK, Response[any]{
		Status: "ok",
		Data:   policies,
		Meta: &Meta{
			Total: len(policies),
		},
	})
}

func (h *PoliciesHandler) showPolicies(c *gin.Context) {
	id := c.Param("id")
	policy, ok := h.service.Policies.Show(id)
	if !ok {
		c.JSON(http.StatusNotFound, Response[any]{
			Status: "error",
			Error:  "policy not found",
		})
		return
	}

	c.JSON(http.StatusOK, Response[any]{
		Status: "ok",
		Data:   policy,
	})

}
