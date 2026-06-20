package port

import (
	"context"

	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
)

type TrackingServerRegistry interface {
	List(ctx context.Context) []trackingserver.TrackingServer
	Get(ctx context.Context, id string) (trackingserver.TrackingServer, error)
	Enabled(ctx context.Context) []trackingserver.TrackingServer
}
