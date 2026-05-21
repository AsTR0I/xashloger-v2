package middleware

import (
	"context"
	"log/slog"
	"runtime/debug"

	"github.com/emiago/sipgo/sip"
)

func Recover(logger *slog.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error(
						"panic recovered",
						slog.String("call_id", CallIDFromContext(ctx)),
						slog.Any("panic", r),
						slog.String("stack", string(debug.Stack())),
					)

					res := sip.NewResponseFromRequest(req, 500, "Server Internal Error", nil)
					_ = tx.Respond(res)
				}
			}()

			next(ctx, req, tx)
		}
	}
}
