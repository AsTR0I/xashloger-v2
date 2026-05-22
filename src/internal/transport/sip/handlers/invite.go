package handlers

import (
	"context"
	"log/slog"
	"net"

	"github.com/emiago/sipgo/sip"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/state"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/middleware"
)

type InviteHandler struct {
	Logger *slog.Logger
	State  *state.AppState
}

func (h *InviteHandler) Handle(
	ctx context.Context,
	req *sip.Request,
	tx sip.ServerTransaction,
) {
	callID := middleware.CallIDFromContext(ctx)
	from := req.From().Address.String()
	fromUser := req.From().Address.User
	to := req.To().Address.String()
	toUser := req.To().Address.User
	contact := req.Contact().Address.String()
	source := req.Source()
	req_ip, req_port, err := net.SplitHostPort(source)
	if err != nil {
		h.Logger.Error(
			"failed to parse source",
			slog.String("source", source),
			slog.String("error", err.Error()),
		)
		req_ip = ""
		req_port = ""
	}

	h.Logger.Info(
		"received invite",
		slog.String("call_id", callID),
		slog.String("from", from),
		slog.String("from_user", fromUser),
		slog.String("to", to),
		slog.String("to_user", toUser),
		slog.String("contact", contact),
		slog.String("source", source),
		slog.String("req_ip", req_ip),
		slog.String("req_port", req_port),
	)

	res := sip.NewResponseFromRequest(req, sip.StatusOK, "OK", nil)

	if err := tx.Respond(res); err != nil {
		h.Logger.Error(
			"invite failed",
			slog.String("call_id", callID),
			slog.String("error", err.Error()),
		)
	}
}
