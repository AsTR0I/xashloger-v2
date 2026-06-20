package rcon

import (
	"context"
	"fmt"
	"log/slog"
)

type Client interface {
	Exec(ctx context.Context, addr, password, cmd string) (string, error)
}

type Service struct {
	client Client
	logger *slog.Logger
}

func New(client Client, logger *slog.Logger) *Service {
	return &Service{
		client: client,
		logger: logger,
	}
}

func (s *Service) Kick(ctx context.Context, addr, password, player string) error {
	cmd := fmt.Sprintf("kick \"%s\"", player)

	_, err := s.client.Exec(ctx, addr, password, cmd)
	if err != nil {
		s.logger.Error("rcon kick failed",
			slog.String("player", player),
			slog.String("err", err.Error()),
		)
	}
	return err
}

func (s *Service) Status(ctx context.Context, addr, password string) (string, error) {
	return s.client.Exec(ctx, addr, password, "status")
}
