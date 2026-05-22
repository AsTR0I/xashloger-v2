package handlers

import (
	"context"

	"github.com/emiago/sipgo/sip"
)

type Handler interface {
	Handle(ctx context.Context, req *sip.Request, tx sip.ServerTransaction)
}
