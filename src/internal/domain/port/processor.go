package port

import (
	"context"
	"net"
)

type Processor interface {
	Process(
		ctx context.Context,
		addr *net.UDPAddr,
		data []byte,
	) error
}
