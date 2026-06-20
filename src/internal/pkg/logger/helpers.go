package logger

import "log/slog"

func WithContext(
	logger *slog.Logger,
	ctx string,
) *slog.Logger {
	return logger.With(
		slog.String("ctx", ctx),
	)
}
