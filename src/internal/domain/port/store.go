package port

import "context"

type CounterStore interface {
	Inc(ctx context.Context, key string, delta int64) (int64, error)
	Get(ctx context.Context, key string) (int64, bool, error)
}
