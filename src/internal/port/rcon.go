package port

import "context"

type RCONClient interface {
	Kick(ctx context.Context, addr, password, cmd string) (string, error)
	Status(ctx context.Context, addr, password, cmd string) (string, error)
}
