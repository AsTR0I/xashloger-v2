package logger

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
)

func New(cfg *config.Config) (*slog.Logger, error) {
	level := parseLevel(cfg.Logging.LogLevel)

	handler, err := newDailyHandler(
		filepath.Join("storage", "logs"),
		level,
		cfg.Logging.LogRetentionDays,
		os.Stdout,
	)
	if err != nil {
		return nil, err
	}

	return slog.New(handler), nil
}
