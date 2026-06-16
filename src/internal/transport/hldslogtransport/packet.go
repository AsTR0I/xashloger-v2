package hldslogtransport

import (
	"context"
	"net"
	"sync"

	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
)

const maxPacketSize = 4096 * 2

type Packet struct {
	Addr *net.UDPAddr
	Data []byte
}

var packetPool = sync.Pool{
	New: func() any {
		buf := make([]byte, maxPacketSize)

		return &Packet{
			Data: buf,
		}
	},
}

func ProcessorHandler(proc port.Processor) Handler {
	return func(ctx context.Context, p *Packet) error {
		return proc.Process(ctx, p.Addr, p.Data)
	}
}
