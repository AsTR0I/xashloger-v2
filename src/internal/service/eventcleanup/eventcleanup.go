package eventcleanup

import (
	"context"
	"log/slog"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
)

type Service struct {
	logger *slog.Logger
	repo   port.EventRepository
	ttl    time.Duration
}

func New(
	logger *slog.Logger,
	repo port.EventRepository,
	ttlDays int,
) *Service {
	return &Service{
		logger: logger,
		repo:   repo,
		ttl:    time.Duration(ttlDays) * 24 * time.Hour,
	}
}
func (s *Service) Start(ctx context.Context) error {
	cleanup := func() {
		before := time.Now().Add(-s.ttl)

		deleted, err := s.repo.DeleteOlderThan(ctx, before)
		if err != nil {
			s.logger.Error(
				"event cleanup failed",
				slog.String("error", err.Error()),
			)
			return
		}

		if deleted > 0 {
			s.logger.Info(
				"events removed",
				slog.Int64("count", deleted),
				slog.Time("before", before),
			)
		}
	}

	// очистка сразу после запуска
	cleanup()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("event cleanup stopped")
			return nil

		case <-ticker.C:
			cleanup()
		}
	}
}
