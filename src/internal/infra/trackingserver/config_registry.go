package trackingserver

import (
	"context"
	"errors"

	domain "github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
	"github.com/AsTR0I/xashloger-v2/internal/infra/config"
)

type ConfigRegistry struct {
	servers []config.TrackingServersConfig
}

func NewConfigRegistry(cfg []config.TrackingServersConfig) *ConfigRegistry {
	return &ConfigRegistry{servers: cfg}
}

func (r *ConfigRegistry) List(ctx context.Context) []domain.TrackingServer {
	out := make([]domain.TrackingServer, 0, len(r.servers))

	for _, s := range r.servers {
		out = append(out, domain.TrackingServer{
			ID:      s.Name + ":" + s.Addr,
			Name:    s.Name,
			Addr:    s.Addr,
			Port:    s.Port,
			Enabled: s.Enabled,
		})
	}

	return out
}

func (r *ConfigRegistry) Enabled(ctx context.Context) []domain.TrackingServer {
	all := r.List(ctx)

	out := make([]domain.TrackingServer, 0)
	for _, s := range all {
		if s.Enabled {
			out = append(out, s)
		}
	}

	return out
}

func (r *ConfigRegistry) Get(ctx context.Context, id string) (domain.TrackingServer, error) {
	for _, s := range r.List(ctx) {
		if s.ID == id {
			return s, nil
		}
	}

	return domain.TrackingServer{}, errors.New("not found")
}
