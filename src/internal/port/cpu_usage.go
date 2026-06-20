package port

import (
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/cpuusage"
)

type CpuUsageStore interface {
	Add(ts time.Time, value float64)

	Latest() (cpuusage.CpuUsageRecord, bool)

	Today() []cpuusage.CpuUsageRecord
	Yesterday() []cpuusage.CpuUsageRecord
	Week() []cpuusage.CpuUsageRecord
}
