package httptransport

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/infra/config"
	"github.com/AsTR0I/xashloger-v2/internal/state"
	"github.com/AsTR0I/xashloger-v2/internal/transport/http/handlers/private"
	"github.com/AsTR0I/xashloger-v2/internal/transport/http/handlers/public"
	"github.com/AsTR0I/xashloger-v2/internal/transport/http/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg    config.WebConfig
	logger *slog.Logger

	engine         *gin.Engine
	server         *http.Server
	state          *state.AppState
	publicHandler  *public.Handler
	privateHandler *private.Handler
}

func New(
	cfg config.WebConfig,
	logger *slog.Logger,
	state *state.AppState,
	publicHandler *public.Handler,
	privateHandler *private.Handler,

) *Server {
	logger.Debug("web cgf", slog.AnyValue(cfg))
	engine := gin.New()
	gin.Logger()
	gin.SetMode(gin.DebugMode)

	s := &Server{
		cfg:            cfg,
		logger:         logger.With(slog.String("component", "web")),
		engine:         engine,
		state:          state,
		publicHandler:  publicHandler,
		privateHandler: privateHandler,
	}

	s.engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "PUT", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "authorization", "content-type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	s.engine.RedirectTrailingSlash = false

	s.routes()
	s.middleware()

	return s
}

func (s *Server) middleware() {
	s.engine.Use(
		middleware.RequestID(),
		middleware.Recover(s.logger),
		middleware.Logging(s.logger),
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
