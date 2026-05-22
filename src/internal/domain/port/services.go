package port

import (
	"context"

	appinfo "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/appinfo"
	policies_domain "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/policies"
)

// Application service ports (use-cases).

type CounterService interface {
	Inc(ctx context.Context, key string, delta int64) (int64, error)
	Get(ctx context.Context, key string) (int64, bool, error)
}

type PolicyService interface {
	Match(from, to string) (*policies_domain.Policy, bool)
	Add(policy policies_domain.Policy) error
	Update(policy policies_domain.Policy) error
	Delete(id string) error
	Show(id string) (*policies_domain.Policy, bool)
	List() []policies_domain.Policy
	Clear()
}

type AppInfoService interface {
	Get(key appinfo.Key) (string, bool)
	Set(key appinfo.Key, value string)
	GetAll() map[string]string
}

