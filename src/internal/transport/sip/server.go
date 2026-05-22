package siptransport

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/emiago/sipgo"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/shared/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/state"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/handlers"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/middleware"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip/router"
)

type Server struct {
	cfg    config.SIPConfig
	logger *slog.Logger

	ua    *sipgo.UserAgent
	srv   *sipgo.Server
	state *state.AppState
}

func New(
	cfg config.SIPConfig,
	logger *slog.Logger,
	state *state.AppState,
) *Server {
	return &Server{
		cfg:    cfg,
		logger: logger.With(slog.String("component", "sip")),
		state:  state,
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

	inviteHandler := &handlers.InviteHandler{
		Logger: s.logger,
		State:  s.state,
	}

	optionsHandler := &handlers.OptionsHandler{
		Logger: s.logger,
		Config: s.cfg,
	}

	noRouteHandler := &handlers.NoRouteHandler{
		Logger: s.logger,
	}

	r := router.New(
		ctx,
		middleware.WithCallID(),
		middleware.Recover(s.logger),
		middleware.Logging(s.logger),
		middleware.ResponseHeaders(globalCustomHeaders),
		middleware.CounterMetrics(s.state.Counters),
	)

	srv.OnInvite(r.Wrap(inviteHandler))
	srv.OnOptions(r.Wrap(optionsHandler))
	srv.OnNoRoute(r.Wrap(noRouteHandler))

	s.logger.Info("sip started", slog.String("addr", addr))

	err = srv.ListenAndServe(ctx, "udp", addr)
	if err != nil && ctx.Err() != nil {
		return nil
	}
	return err
}
