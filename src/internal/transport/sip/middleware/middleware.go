package middleware

import (
	"context"

	"github.com/emiago/sipgo/sip"
)

type Handler func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction)

type Middleware func(next Handler) Handler

func Chain(handler Handler, mws ...Middleware) Handler {
	h := handler
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
