package handlers

import (
	"context"
	"log/slog"

	"github.com/emiago/sipgo/sip"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
)

type OptionsHandler struct {
	Logger *slog.Logger
	Config config.SIPConfig
}

func (h *OptionsHandler) Handle(
	ctx context.Context,
	req *sip.Request,
	tx sip.ServerTransaction,
) {
	if h.Config.OptionsEnabled != nil && !*h.Config.OptionsEnabled {
		return
	}

	res := sip.NewResponseFromRequest(req, sip.StatusOK, "OK", nil)

	if err := tx.Respond(res); err != nil {
		h.Logger.Error(
			"options failed",
			slog.String("error", err.Error()),
		)
	}
}
