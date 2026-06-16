package hldslogtransport

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"runtime"
	"sync"

	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
	"github.com/AsTR0I/xashloger-v2/internal/infra/config"
	"github.com/AsTR0I/xashloger-v2/internal/state"
)

var (
	workerCount = runtime.GOMAXPROCS(0)
	queueSize   = 10000
)

type Server struct {
	cfg    config.HldsLogConfig
	logger *slog.Logger

	processor port.Processor
	handler   Handler

	conn *net.UDPConn

	jobs chan *Packet
	wg   sync.WaitGroup
}

func New(
	cfg config.HldsLogConfig,
	logger *slog.Logger,
	state *state.AppState,
	proc port.Processor,
) *Server {
	allowed := map[string]bool{}

	for _, ip := range cfg.AllowedIPv4 {
		allowed[ip] = true
	}

	srv := &Server{
		cfg:       cfg,
		logger:    logger.With(slog.String("component", "hldslog")),
		jobs:      make(chan *Packet, queueSize),
		processor: proc,
	}

	srv.handler = Chain(
		FirewallMiddleware(srv.logger, allowed),
		LoggingMiddleware(srv.logger),
	)(
		ProcessorHandler(srv.processor),
	)

	return srv
}

func (s *Server) Start(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.BindHost, s.cfg.BindPort)

	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return fmt.Errorf("resolve udp addr: %w", err)
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return fmt.Errorf("listen udp: %w", err)
	}

	s.conn = conn

	// workers
	for i := 0; i < workerCount; i++ {
		s.wg.Add(1)

		go func(id int) {
			defer s.wg.Done()
			s.worker(ctx, id, s.jobs)
		}(i)
	}

	// shutdown
	go func() {
		<-ctx.Done()
		s.logger.Info("udp shutdown started")
		_ = conn.Close()
		s.logger.Info("udp shutdown completed")
	}()

	s.logger.Info("udp server started", slog.String("addr", addr))

	buf := make([]byte, maxPacketSize)

	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				break
			}

			return fmt.Errorf("udp read: %w", err)
		}

		pkt := packetPool.Get().(*Packet)

		copy(pkt.Data, buf[:n])
		pkt.Data = pkt.Data[:n]
		pkt.Addr = remoteAddr

		select {
		case s.jobs <- pkt:

		case <-ctx.Done():
			pkt.Addr = nil
			pkt.Data = pkt.Data[:0]
			packetPool.Put(pkt)
			return nil

		default:
			s.logger.Error("packet dropped",
				slog.String("from", remoteAddr.String()),
			)

			pkt.Addr = nil
			pkt.Data = pkt.Data[:0]
			packetPool.Put(pkt)
		}
	}

	close(s.jobs)
	s.wg.Wait()
	s.logger.Info("udp shutdown completed")
	return nil
}
