package middleware

import (
	"context"
	"log/slog"
	"net"

	"github.com/emiago/sipgo/sip"

	sharedip "github.com/lazutotchkin/CocobriMVNOProxy/internal/shared/ip"
)

func IPWhitelist(allowed []string) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			host, _, err := net.SplitHostPort(req.Source())
			if err != nil {
				host = req.Source()
			}

			if !sharedip.IsAllowed(host, allowed) {
				res := sip.NewResponseFromRequest(req, 403, "Forbidden", nil)
				_ = tx.Respond(res)
				return
			}

			next(ctx, req, tx)
		}
	}
}

func IPFirewall(allowed []string, logger *slog.Logger) func(r *sip.Request) {
	return func(r *sip.Request) {
		host, _, err := net.SplitHostPort(r.Source())
		if err != nil {
			host = r.Source()
		}

		ip := net.ParseIP(host)
		if ip == nil {
			logger.Warn("invalid source ip", "source", r.Source())
			return
		}

		if !sharedip.IsAllowed(host, allowed) {
			logger.Warn("blocked by ip firewall", "ip", host)
			return
		}
	}
}
