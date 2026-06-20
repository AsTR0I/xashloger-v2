package cpuusage

import (
	"context"
	"log/slog"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/cpuusage"
	"github.com/AsTR0I/xashloger-v2/internal/port"
	"github.com/shirou/gopsutil/v4/cpu"
)

type Service struct {
	store  port.CpuUsageStore
	logger *slog.Logger
}

func New(
	store port.CpuUsageStore,
	logger *slog.Logger,
) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

func (s *Service) Start(ctx context.Context) error {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	s.collect()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.collect()
		}
	}
}

func (s *Service) collect() {
	values, err := cpu.Percent(0, false)
	if err != nil {
		s.logger.Error("cpu usage collect failed", "error", err)
		return
	}

	if len(values) == 0 {
		return
	}

	s.store.Add(
		time.Now(),
		values[0],
	)
}

func (s *Service) Today() []cpuusage.CpuUsageRecord {
	return s.store.Today()
}

func (s *Service) Yesterday() []cpuusage.CpuUsageRecord {
	return s.store.Yesterday()
}

func (s *Service) Week() []cpuusage.CpuUsageRecord {
	return s.store.Week()
}
