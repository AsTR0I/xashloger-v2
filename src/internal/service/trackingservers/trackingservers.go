package trackingservers

import (
	"context"
	"log/slog"

	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
)

type Service struct {
	store  port.TrackingServersStore
	logger *slog.Logger
}

func New(store port.TrackingServersStore, logger *slog.Logger) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

func (s *Service) List(ctx context.Context) []trackingserver.TrackingServer {
	return s.store.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (trackingserver.TrackingServer, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) Enabled(ctx context.Context) []trackingserver.TrackingServer {
	return s.store.Enabled(ctx)
}

func (s *Service) GetByServerAddr(ctx context.Context, addr string) (trackingserver.TrackingServer, error) {
	return s.store.GetByServerAddr(ctx, addr)
}
