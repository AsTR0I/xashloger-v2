package middleware

import (
	"context"

	"github.com/emiago/sipgo/sip"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/metrics"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/port"
)

func CounterMetrics(counters port.CounterService) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			// fmt.Println("req.Method=", req.Method, "supported methods:", sip.INVITE, sip.OPTIONS)
			switch req.Method {
			case sip.INVITE:
				counters.Inc(ctx, metrics.InviteRequests, 1)
			case sip.OPTIONS:
				counters.Inc(ctx, metrics.OptionsRequests, 1)
			}
			next(ctx, req, tx)
		}
	}
}
