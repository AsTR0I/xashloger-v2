package port

import (
	"context"
	"time"
)

type EventRepository interface {
	DeleteOlderThan(
		ctx context.Context,
		before time.Time,
	) (int64, error)
}
