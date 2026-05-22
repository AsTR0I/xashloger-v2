package appinfo

import (
	"log/slog"

	appinfo "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/port"
)

type Service struct {
	store  port.AppInfoStore
	logger *slog.Logger
}

func New(store port.AppInfoStore, logger *slog.Logger) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}
func (s *Service) Get(key appinfo.Key) (string, bool) {
	return s.store.Get(key)
}

func (s *Service) Set(key appinfo.Key, value string) {
	s.store.Set(key, value)

	s.logger.Debug("appinfo set",
		slog.String("key", string(key)),
		slog.String("value", value),
	)
}

func (s *Service) GetAll() map[string]string {
	return s.store.GetAll()
}
