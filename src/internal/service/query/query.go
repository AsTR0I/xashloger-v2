package query

import (
	"context"

	"github.com/AsTR0I/xashloger-v2/internal/domain/player"
	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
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
