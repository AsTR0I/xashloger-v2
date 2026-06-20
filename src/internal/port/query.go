package port

import (
	"context"

	"github.com/AsTR0I/xashloger-v2/internal/domain/event"
	"github.com/AsTR0I/xashloger-v2/internal/domain/player"
)

type QueryRepository interface {
	IsAutokickPlayer(ctx context.Context, name string) (bool, error)
	IsIPBlackListed(ctx context.Context, ip string) (bool, error)
	IsFiltered(ctx context.Context, filterType, value string) (bool, error)
	ListPlayers(ctx context.Context, limit, offset int, searchFilter string, period string,
	) ([]player.PublicPlayerDTO, int64, error)
	GetPlayer(
		ctx context.Context,
		name string,
	) (*player.PlayerDTO, error)
	ListEvents(ctx context.Context, limit, offset int, searchFilter string,
		serverFilter string,
		typeFilter string) ([]event.PublicEventDTO, int64, error)
}
