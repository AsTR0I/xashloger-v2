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
	ruri := req.Recipient.User
	callID := middleware.CallIDFromContext(ctx)
	// callId := req.CallID().Value()
	via := req.Via()
	from := req.From().Address.String()
	fromUser := req.From().Address.User
	to := req.To().Address.String()
	toUser := req.To().Address.User
	contact := req.Contact().Address.String()
	cseq := req.CSeq()
	seq := cseq.SeqNo
	seqMethod := cseq.MethodName.String()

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

	transport := req.Transport()

	h.Logger.Info(
		"received invite",
		slog.String("call_id", callID),
		slog.String("ruri", ruri),
		slog.String("via", via.String()),
		slog.String("from", from),
		slog.String("from_user", fromUser),
		slog.String("to", to),
		slog.String("to_user", toUser),
		slog.String("contact", contact),
		slog.Int("seq", int(seq)),
		slog.String("seq_method", seqMethod),
		slog.String("source", source),
		slog.String("req_ip", req_ip),
		slog.String("req_port", req_port),
		slog.String("transport", transport),
	)

	policy, found := h.State.Policies.Match(fromUser, ruri)

	var res *sip.Response

	if !found {
		res = sip.NewResponseFromRequest(
			req,
			sip.StatusInternalServerError,
			"Internal Server Error",
			nil,
		)

		res.AppendHeader(sip.NewHeader("Test", "12345"))

		if err := tx.Respond(res); err != nil {
			h.Logger.Error(
				"invite failed",
				slog.String("call_id", callID),
				slog.String("error", err.Error()),
			)
		}

		return
	}

	switch policy.Action {
	case "redirect":
		res = sip.NewResponseFromRequest(
			req,
			sip.StatusMovedTemporarily,
			"Moved Temporarily",
			nil,
		)
		res.AppendHeader(sip.NewHeader("Contact", policy.RedirectTarget))
	case "reject":
		res = sip.NewResponseFromRequest(
			req,
			sip.StatusInternalServerError,
			"Internal Server Error",
			nil,
		)
	default:
		res = sip.NewResponseFromRequest(
			req,
			sip.StatusInternalServerError,
			"Internal Server Error",
			nil,
		)
	}

	res.AppendHeader(sip.NewHeader("Test", "12345"))

	if err := tx.Respond(res); err != nil {
		h.Logger.Error(
			"invite failed",
			slog.String("call_id", callID),
			slog.String("error", err.Error()),
		)
	}
}
