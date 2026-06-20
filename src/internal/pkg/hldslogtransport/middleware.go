package hldslogtransport

import (
	"context"
	"log/slog"
)

type Middleware func(next Handler) Handler

type Handler func(ctx context.Context, p *Packet) error

func Chain(mw ...Middleware) Middleware {
	return func(final Handler) Handler {
		for i := len(mw) - 1; i >= 0; i-- {
			final = mw[i](final)
		}
		return final
	}
}

func LoggingMiddleware(logger *slog.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, p *Packet) error {
			logger.Debug("packet received",
				slog.String("from", p.Addr.String()),
				slog.Int("bytes", len(p.Data)),
			)

			return next(ctx, p)
		}
	}
}

func FirewallMiddleware(
	logger *slog.Logger,
	allowed map[string]bool,
) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, p *Packet) error {
			ip := p.Addr.IP.String()

			if len(allowed) > 0 && !allowed[ip] {
				logger.Warn(
					"packet blocked",
					slog.String("ip", ip),
				)

				return nil
			}

			return next(ctx, p)
		}
	}
}
