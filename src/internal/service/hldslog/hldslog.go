package hldslog

import (
	"context"
	"errors"
	"log/slog"

	"github.com/AsTR0I/xashloger-v2/internal/domain/hldslog"
	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
	"github.com/AsTR0I/xashloger-v2/internal/service/rcon"
	"github.com/AsTR0I/xashloger-v2/internal/service/trackingservers"
)

type Service struct {
	logger  *slog.Logger
	store   port.LogStore
	repo    port.QueryRepository
	rcon    *rcon.Service
	servers *trackingservers.Service
}

type MiddlewareResult struct {
	Allow  bool
	Reason string
}

func New(logger *slog.Logger, store port.LogStore, repo port.QueryRepository, rcon *rcon.Service) *Service {
	return &Service{
		logger: logger.With(slog.String("component", "hldslog")),
		store:  store,
		repo:   repo,
		rcon:   rcon,
	}
}

func (s *Service) Handle(
	ctx context.Context,
	log *hldslog.Log,
) error {

	mwResult, err := s.middleware(ctx, log)
	if err != nil {
		return err
	}

	if !mwResult.Allow {

		player := log.Player
		reason := mwResult.Reason
		serverAddr := log.ServerIP

		go func() {
			bg := context.Background()

			srv, err := s.servers.GetByServerAddr(bg, serverAddr)
			if err != nil {
				s.logger.Error("server resolve failed",
					slog.String("err", err.Error()),
				)
				return
			}

			if err := s.rcon.Kick(bg, srv.Addr, srv.Password, player); err != nil {
				s.logger.Error("rcon kick failed",
					slog.String("err", err.Error()),
					slog.String("player", player),
				)
			}
		}()

		return errors.New(reason)
	}

	switch log.Type {
	case "connected":
		return s.handleConnected(ctx, log)
	case "disconnected":
		return s.handleDisconnected(ctx, log)
	case "killed":
		return s.handleKill(ctx, log)
	case "say":
		return s.handleSay(ctx, log)
	case "suicide":
		return s.handleSuicide(ctx, log)
	case "name_change":
		return s.handleNameChange(ctx, log)
	}
	s.logger.Debug(
		"handle log",
		slog.String("type", log.Type),
	)
	return errors.New("unrecognized log type")
}

func (s *Service) middleware(
	ctx context.Context,
	log *hldslog.Log,
) (*MiddlewareResult, error) {

	res := &MiddlewareResult{Allow: true}

	autokick, err := s.repo.IsAutokickPlayer(ctx, log.Player)
	if err != nil {
		s.logger.Warn("autokick check failed", slog.String("err", err.Error()))
	}

	ipBlocked, err := s.repo.IsIPBlackListed(ctx, log.SourceIP)
	if err != nil {
		s.logger.Warn("ip blacklist check failed", slog.String("err", err.Error()))
	}

	nameFiltered, err := s.repo.IsFiltered(ctx, "name", log.Player)
	if err != nil {
		s.logger.Warn("name filter failed", slog.String("err", err.Error()))
	}

	messageFiltered, err := s.repo.IsFiltered(ctx, "message", log.Message)
	if err != nil {
		s.logger.Warn("message filter failed", slog.String("err", err.Error()))
	}

	if autokick || ipBlocked || nameFiltered || messageFiltered {
		res.Allow = false
		res.Reason = "filter match"
	}

	return res, nil
}

func (s *Service) handleKill(
	ctx context.Context,
	log *hldslog.Log,
) error {

	err := s.store.Save(ctx, log)
	if err != nil {
		return err
	}

	// TODO: stats update
	// s.store.IncFrags(log.Player)
	// s.store.IncDeaths(log.Target)

	return nil
}

func (s *Service) handleConnected(
	ctx context.Context,
	log *hldslog.Log,
) error {
	if err := s.store.Save(ctx, log); err != nil {
		return err
	}

	// 2. обновляем состояние игрока (если есть такая логика)
	// например last visited / online status
	// s.store.UpdatePlayerOnline(log.Player, true)
	// s.store.UpdateLastVisited(log.Player, log.Timestamp.UTC())
	return nil
}

func (s *Service) handleDisconnected(
	ctx context.Context,
	log *hldslog.Log,
) error {
	// if err := s.store.Save(ctx, log); err != nil {
	// 	return err
	// }

	// 2. обновляем состояние игрока (если есть такая логика)
	// например last visited / online status
	// s.store.UpdatePlayerOnline(log.Player, true)
	// s.store.UpdateLastVisited(log.Player, log.Timestamp.UTC())
	return nil
}

func (s *Service) handleSay(
	ctx context.Context,
	log *hldslog.Log,
) error {
	if err := s.store.Save(ctx, log); err != nil {
		return err
	}
	return nil
}

func (s *Service) handleSuicide(
	ctx context.Context,
	log *hldslog.Log,
) error {
	if err := s.store.Save(ctx, log); err != nil {
		return err
	}
	return nil
}

func (s *Service) handleNameChange(
	ctx context.Context,
	log *hldslog.Log,
) error {
	if err := s.store.Save(ctx, log); err != nil {
		return err
	}
	return nil
}
