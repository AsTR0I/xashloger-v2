package httptransport

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/state"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/http/middleware"
)

type Server struct {
	cfg    config.WebConfig
	logger *slog.Logger

	engine *gin.Engine
	server *http.Server
	state  *state.AppState
}

func New(
	cfg config.WebConfig,
	logger *slog.Logger,
	state *state.AppState,
) *Server {
	engine := gin.New()

	s := &Server{
		cfg:    cfg,
		logger: logger.With(slog.String("component", "web")),
		engine: engine,
		state:  state,
	}

	s.routes()
	s.middleware()

	return s
}

func (s *Server) middleware() {
	s.engine.Use(
		middleware.RequestID(),
		middleware.Recover(s.logger),
		middleware.Logging(s.logger),
		middleware.IPWhitelist(s.cfg.AllowedIPv4),
	)
}

func (s *Server) Start(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.BindHost, s.cfg.BindPort)

	s.server = &http.Server{
		Addr:    addr,
		Handler: s.engine,
	}

	go func() {
		<-ctx.Done()

		s.logger.Info("http shutdown started")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("http shutdown failed", slog.String("error", err.Error()))
		}

		s.logger.Info("http shutdown completed")
	}()

	s.logger.Info("http started", slog.String("addr", addr))

	err := s.server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
