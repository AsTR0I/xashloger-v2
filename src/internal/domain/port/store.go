package port

import (
	"context"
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
