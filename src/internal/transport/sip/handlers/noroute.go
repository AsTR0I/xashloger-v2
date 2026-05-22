package handlers

import (
	"context"
	"log/slog"

	"github.com/emiago/sipgo/sip"
)

type NoRouteHandler struct {
	Logger *slog.Logger
}

func (h *NoRouteHandler) Handle(
	ctx context.Context,
	req *sip.Request,
	tx sip.ServerTransaction,
) {
	err := tx.Respond(
		sip.NewResponseFromRequest(
			req,
			sip.StatusMethodNotAllowed,
			"Method Not Allowed",
			nil,
		),
	)

	if err != nil {
		h.Logger.Error(
			"noroute failed",
			slog.String("error", err.Error()),
		)
	}
}
