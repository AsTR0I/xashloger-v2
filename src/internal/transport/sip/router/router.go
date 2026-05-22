package router

import (
	"context"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/handlers"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/middleware"
)

type Router struct {
	ctx context.Context
	mws []middleware.Middleware
}

func New(
	ctx context.Context,
	mws ...middleware.Middleware,
) *Router {
	return &Router{
		ctx: ctx,
		mws: mws,
	}
}

func (r *Router) Wrap(h handlers.Handler) sipgo.RequestHandler {
	chain := middleware.Chain(
		h.Handle,
		r.mws...,
	)

	return func(req *sip.Request, tx sip.ServerTransaction) {
		chain(r.ctx, req, tx)
	}
}
