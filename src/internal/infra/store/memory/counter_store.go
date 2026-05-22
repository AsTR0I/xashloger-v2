package memory

import (
	"context"
	"fmt"
	"sync"
)

type CounterStore struct {
	mu       sync.RWMutex
	counters map[string]int64
}

func NewCounterStore() *CounterStore {
	return &CounterStore{
		counters: map[string]int64{},
	}
}

func (s *CounterStore) Inc(ctx context.Context, key string, delta int64) (int64, error) {
	if key == "" {
		return 0, fmt.Errorf("counter key cannot be empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.counters[key] += delta
	return s.counters[key], nil
}

func (s *CounterStore) Get(ctx context.Context, key string) (int64, bool, error) {
	if key == "" {
		return 0, false, fmt.Errorf("counter key cannot be empty")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.counters[key]
	return v, ok, nil
}
