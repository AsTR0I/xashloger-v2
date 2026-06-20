package port

import (
	"context"

	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
)

type Store interface {
	Set(key string, value any)
	Get(key string) (any, bool)
	Delete(key string)
}

type CounterStore interface {
	Inc(ctx context.Context, key string, delta int64) (int64, error)
	Get(ctx context.Context, key string) (int64, bool, error)
}

type TrackingServersStore interface {
	List(ctx context.Context) []trackingserver.TrackingServer
	Get(ctx context.Context, id string) (trackingserver.TrackingServer, error)
	Enabled(ctx context.Context) []trackingserver.TrackingServer
	GetByServerAddr(ctx context.Context, addr string) (trackingserver.TrackingServer, error)
}
