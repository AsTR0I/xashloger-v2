package processor

import (
	"context"
	"log/slog"
	"net"

	"github.com/AsTR0I/xashloger-v2/internal/service/hldslog"
	"github.com/AsTR0I/xashloger-v2/internal/service/hldsparser"
	"github.com/AsTR0I/xashloger-v2/internal/state"
)

type Processor struct {
	logger  *slog.Logger
	state   *state.AppState
	parser  *hldsparser.Parser
	service *hldslog.Service
}

func New(
	logger *slog.Logger,
	state *state.AppState,
	parser *hldsparser.Parser,
	service *hldslog.Service,
) *Processor {
	return &Processor{
		logger:  logger.With(slog.String("component", "hldslog")),
		state:   state,
		parser:  parser,
		service: service,
	}
}

func (p *Processor) Process(
	ctx context.Context,
	addr *net.UDPAddr,
	data []byte,
) error {
	serverIp := addr.String()
	p.logger.Info(
		"log received",
		slog.String("from", serverIp),
		slog.String("message", string(data)),
	)

	p.state.Counters.Inc(ctx, "hlds_log_rec", 1)

	// parsing
	raw := string(data)

	logEntry, err := p.parser.Parse(raw, serverIp)
	if err != nil {
		return err
	}

	p.logger.Debug("logEntry",
		slog.Any("entry", logEntry),
	)

	err = p.service.Handle(ctx, logEntry)
	if err != nil {
		return err
	}

	hldsLogProcessedCount, _, err := p.state.Counters.Get(ctx, "hlds_log_rec")
	if err != nil {
		p.logger.Error("hlds_log_processed_count_err:", err.Error())
	}
	p.logger.Debug("hlds_log_processed", slog.Int64("count", hldsLogProcessedCount))
	return nil
}
