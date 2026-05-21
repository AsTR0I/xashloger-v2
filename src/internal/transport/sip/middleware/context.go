package middleware

import (
	"context"

	"github.com/emiago/sipgo/sip"
)

type ctxKey string

const (
	callIDKey ctxKey = "call_id"
)

func WithCallID() Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			callID := extractCallID(req)
			next(context.WithValue(ctx, callIDKey, callID), req, tx)
		}
	}
}

func CallIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(callIDKey).(string)
	return v
}

func extractCallID(req *sip.Request) string {
	h := req.GetHeader("Call-ID")
	if h == nil {
		return ""
	}
	return h.Value()
}
