package private

import (
	"log/slog"

	"github.com/AsTR0I/xashloger-v2/internal/service/cpuusage"
	"github.com/AsTR0I/xashloger-v2/internal/service/query"
	"github.com/AsTR0I/xashloger-v2/internal/service/rcon"
	"github.com/AsTR0I/xashloger-v2/internal/service/trackingservers"
)

type Handler struct {
	query           *query.Service
	trackingservers *trackingservers.Service
	rcon            *rcon.Service
	cpuUsage        *cpuusage.Service
	logger          *slog.Logger
}

func New(logger *slog.Logger, query *query.Service, trackingservers *trackingservers.Service, rcon *rcon.Service, cpuUsage *cpuusage.Service) *Handler {
	return &Handler{
		logger:          logger,
		query:           query,
		trackingservers: trackingservers,
		rcon:            rcon,
		cpuUsage:        cpuUsage,
	}
}
