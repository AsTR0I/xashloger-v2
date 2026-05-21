package middleware

import (
	"context"
	"log/slog"
	"time"

	"github.com/emiago/sipgo/sip"
)

func Logging(logger *slog.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			start := time.Now()
			logger.Info(
				"sip request received",
				slog.String("call_id", CallIDFromContext(ctx)),
				slog.String("method", string(req.Method)),
				slog.String("source", req.Source()),
			)

			next(ctx, req, tx)
			latency := time.Since(start)

			logger.Info(
				"sip request processed",
				slog.String("call_id", CallIDFromContext(ctx)),
				slog.String("method", string(req.Method)),
				slog.String("source", req.Source()),
				slog.Duration("latency", latency),
			)
		}
	}
}
