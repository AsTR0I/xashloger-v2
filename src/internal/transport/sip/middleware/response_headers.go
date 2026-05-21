package middleware

import (
	"context"
	"strings"

	"github.com/emiago/sipgo/sip"
)

type responseHeadersTx struct {
	sip.ServerTransaction
	headers map[string]string
}

func (t *responseHeadersTx) Respond(res *sip.Response) error {
	if res != nil {
		for k, v := range t.headers {
			if len(res.GetHeaders(k)) > 0 {
				res.ReplaceHeader(sip.NewHeader(k, v))
				continue
			}
			res.AppendHeader(sip.NewHeader(k, v))
		}
	}
	return t.ServerTransaction.Respond(res)
}

func ResponseHeaders(headers map[string]string) Middleware {
	normalized := make(map[string]string, len(headers))
	for k, v := range headers {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		normalized[key] = v
	}

	return func(next Handler) Handler {
		return func(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
			next(ctx, req, &responseHeadersTx{
				ServerTransaction: tx,
				headers:           normalized,
			})
		}
	}
}

