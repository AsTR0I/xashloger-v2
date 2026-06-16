package port

import (
	"context"

	appinfo "github.com/AsTR0I/xashloger-v2/internal/domain/appinfo"
)

// Application service ports (use-cases).

type CounterService interface {
	Inc(ctx context.Context, key string, delta int64) (int64, error)
	Get(ctx context.Context, key string) (int64, bool, error)
}

type AppInfoService interface {
	Get(key appinfo.Key) (string, bool)
	Set(key appinfo.Key, value string)
	GetAll() map[string]string
}
