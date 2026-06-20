package hldslogtransport

import (
	"context"
	"log/slog"
)

func (s *Server) worker(
	ctx context.Context,
	id int,
	jobs <-chan *Packet,
) {
	s.logger.Info("worker started", slog.Int("worker_id", id))

	defer s.logger.Info("worker stopped", slog.Int("worker_id", id))

	for pkt := range jobs {
		err := s.handler(ctx, pkt)
		if err != nil {
			s.logger.Error("processor err", slog.String("err", err.Error()))
		}
		pkt.Addr = nil
		pkt.Data = pkt.Data[:0]
		packetPool.Put(pkt)
	}
}
