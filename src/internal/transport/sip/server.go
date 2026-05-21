package siptransport

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/shared/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/middleware"
)

type Server struct {
	cfg    config.SIPConfig
	logger *slog.Logger

	ua  *sipgo.UserAgent
	srv *sipgo.Server
}

func New(
	cfg config.SIPConfig,
	logger *slog.Logger,
) *Server {
	return &Server{
		cfg:    cfg,
		logger: logger.With("transport", "sip"),
	}
}

func (s *Server) Start(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.BindHost, s.cfg.BindPort)

	sipgoUserAgentOption := []sipgo.UserAgentOption{
		sipgo.WithUserAgent(appinfo.GetFullVersion()),
	}

	ua, err := sipgo.NewUA(sipgoUserAgentOption...)
	if err != nil {
		return err
	}
	s.ua = ua

	sipgoServerOptions := []sipgo.ServerOption{
		sipgo.WithServerLogger(s.logger),
	}

	srv, err := sipgo.NewServer(ua, sipgoServerOptions...)
	if err != nil {
		return err
	}

	srv.ServeRequest(middleware.IPFirewall(s.cfg.AllowedIPv4, s.logger))

	s.srv = srv

	globalCustomHeaders := map[string]string{
		"Server": appinfo.GetFullVersion(),
	}

	base := func(handler middleware.Handler) sipgo.RequestHandler {
		chain := middleware.Chain(
			handler,
			middleware.WithCallID(),
			middleware.Recover(s.logger),
			middleware.Logging(s.logger),
			middleware.ResponseHeaders(globalCustomHeaders),
			// middleware.IPWhitelist(s.cfg.AllowedIPv4),
		)

		return func(req *sip.Request, tx sip.ServerTransaction) {
			chain(ctx, req, tx)
		}
	}

	// srv.OnInvite(base(s.handleInvite))
	srv.OnOptions(base(s.handleOptions))
	srv.OnNoRoute(base(s.handleNoRoute))

	s.logger.Info("sip started", slog.String("addr", addr))

	err = srv.ListenAndServe(ctx, "udp", addr)
	if err != nil && ctx.Err() != nil {
		return nil
	}
	return err
}

// func (s *Server) handleInvite(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
// 	callID := middleware.CallIDFromContext(ctx)
// 	res := sip.NewResponseFromRequest(req, sip.StatusOK, "OK", nil)
// 	err := tx.Respond(res)
// 	if err != nil {
// 		s.logger.Error("Failed to respond to INVITE", slog.String("call_id", callID), slog.String("error", err.Error()))
// 	}
// }

func (s *Server) handleOptions(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
	if s.cfg.OptionsEnabled != nil && !*s.cfg.OptionsEnabled {
		return
	}
	res := sip.NewResponseFromRequest(req, sip.StatusOK, "OK", nil)
	err := tx.Respond(res)
	if err != nil {
		s.logger.Error("Failed to respond to OPTIONS", slog.String("error", err.Error()))
	}
}

func (s *Server) handleNoRoute(ctx context.Context, req *sip.Request, tx sip.ServerTransaction) {
	err := tx.Respond(sip.NewResponseFromRequest(req, sip.StatusMethodNotAllowed, "Method Not Allowed", nil))
	if err != nil {
		s.logger.Error("Failed to respond to NO_ROUTE", slog.String("error", err.Error()))
	}
}

func headerValue(h sip.Header) string {
	if h == nil {
		return ""
	}
	return h.Value()
}

func parseSourceIP(source string) net.IP {
	host, _, err := net.SplitHostPort(source)
	if err == nil {
		return net.ParseIP(host)
	}
	return net.ParseIP(source)
}
