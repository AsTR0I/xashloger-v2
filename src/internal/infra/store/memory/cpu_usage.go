package memory

import (
	"sort"
	"sync"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/cpuusage"
)

type CpuUsageStore struct {
	mu      sync.RWMutex
	records []cpuusage.CpuUsageRecord
}

func NewCpuUsageStore() *CpuUsageStore {
	return &CpuUsageStore{
		records: make([]cpuusage.CpuUsageRecord, 0),
	}
}

func (s *CpuUsageStore) Add(ts time.Time, value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records = append(s.records, cpuusage.CpuUsageRecord{
		Timestamp: ts,
		Value:     value,
	})

	cutoff := ts.Add(-7 * 24 * time.Hour)

	idx := 0

	for idx < len(s.records) &&
		s.records[idx].Timestamp.Before(cutoff) {
		idx++
	}

	if idx > 0 {
		s.records = append([]cpuusage.CpuUsageRecord(nil), s.records[idx:]...)
	}
}

func (s *CpuUsageStore) Latest() (cpuusage.CpuUsageRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.records) == 0 {
		return cpuusage.CpuUsageRecord{}, false
	}

	return s.records[len(s.records)-1], true
}

func (s *CpuUsageStore) Today() []cpuusage.CpuUsageRecord {
	now := time.Now()

	from := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		now.Location(),
	)

	return s.getByPeriod(from, now)
}

func (s *CpuUsageStore) Yesterday() []cpuusage.CpuUsageRecord {
	now := time.Now()

	startToday := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		now.Location(),
	)

	from := startToday.Add(-24 * time.Hour)
	to := startToday

	return s.getByPeriod(from, to)
}

func (s *CpuUsageStore) Week() []cpuusage.CpuUsageRecord {
	now := time.Now()

	return s.getByPeriod(
		now.Add(-7*24*time.Hour),
		now,
	)
}

func (s *CpuUsageStore) getByPeriod(
	from, to time.Time,
) []cpuusage.CpuUsageRecord {

	s.mu.RLock()
	defer s.mu.RUnlock()

	start := sort.Search(
		len(s.records),
		func(i int) bool {
			return !s.records[i].Timestamp.Before(from)
		},
	)

	end := sort.Search(
		len(s.records),
		func(i int) bool {
			return s.records[i].Timestamp.After(to)
		},
	)

	result := make([]cpuusage.CpuUsageRecord, end-start)

	copy(result, s.records[start:end])

	return result
}
