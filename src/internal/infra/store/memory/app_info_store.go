package memory

import (
	"sync"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/appinfo"
)

type AppInfoStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewAppInfoStore() *AppInfoStore {
	return &AppInfoStore{
		data: make(map[string]string),
	}
}

func (s *AppInfoStore) Set(key appinfo.Key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[string(key)] = value
}

func (s *AppInfoStore) Get(key appinfo.Key) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[string(key)]
	return v, ok
}

func (s *AppInfoStore) GetAll() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	copy := make(map[string]string, len(s.data))
	for k, v := range s.data {
		copy[k] = v
	}
	return copy
}
