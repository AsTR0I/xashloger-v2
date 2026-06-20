package query

import (
	"context"
	"net/http"

	"github.com/AsTR0I/xashloger-v2/internal/domain/event"
	"github.com/AsTR0I/xashloger-v2/internal/domain/player"
	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
	sharedip "github.com/AsTR0I/xashloger-v2/internal/shared/ip"
	"github.com/gin-gonic/gin"
)

type Service struct {
	repo port.QueryRepository
}

func New(repo port.QueryRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) ListPlayers(
	ctx context.Context,
	limit int,
	offset int,
	searchFilter string,
	period string,
) ([]player.PublicPlayerDTO, int64, error) {
	return s.repo.ListPlayers(ctx, limit, offset, searchFilter, period)
}

func (s *Service) ListEvents(
	ctx context.Context,
	limit int,
	offset int,
	searchFilter string,
	serverFilter string,
	typeFilter string,
) ([]event.PublicEventDTO, int64, error) {
	return s.repo.ListEvents(ctx, limit, offset, searchFilter, serverFilter, typeFilter)
}

func (h *Service) CheckIP(c *gin.Context) {
	clientIP := c.ClientIP()
	allowedIPs := c.GetStringSlice("allowed_ips")
	if allowedIPs == nil {
		allowedIPs = []string{}
	}

	allowed := sharedip.IsAllowed(clientIP, allowedIPs)

	c.JSON(http.StatusOK, gin.H{
		"allowed": allowed,
		"ip":      clientIP,
	})
}
