package metrics

import (
	"context"
	"log/slog"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/port"
)

type Service struct {
	store  port.CounterStore
	logger *slog.Logger
}

func New(store port.CounterStore, logger *slog.Logger) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

func (c *Service) Inc(ctx context.Context, key string, delta int64) (int64, error) {
	val, err := c.store.Inc(ctx, key, delta)

	if err != nil {
		c.logger.Error("counter increment failed",
			slog.String("key", key),
			slog.String("error", err.Error()),
		)
		return 0, err
	}

	c.logger.Debug("counter incremented",
		slog.String("key", key),
		slog.Int64("value", val),
	)

	return val, nil
}

func (c *Service) Get(ctx context.Context, key string) (int64, bool, error) {
	return c.store.Get(ctx, key)
}
