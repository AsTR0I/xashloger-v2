package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
)

type TrackingServersStore struct {
	mu     sync.RWMutex
	byID   map[string]trackingserver.TrackingServer
	byAddr map[string]string // addr -> id
}

func NewTrackingServersStore() *TrackingServersStore {
	return &TrackingServersStore{
		byID:   make(map[string]trackingserver.TrackingServer),
		byAddr: make(map[string]string),
	}
}

// List returns all servers
func (s *TrackingServersStore) List(ctx context.Context) []trackingserver.TrackingServer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]trackingserver.TrackingServer, 0, len(s.byID))

	for _, v := range s.byID {
		out = append(out, v)
	}

	return out
}

// Get by ID (server key: name:addr or whatever you use)
func (s *TrackingServersStore) Get(ctx context.Context, id string) (trackingserver.TrackingServer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.byID[id]
	if !ok {
		return trackingserver.TrackingServer{}, fmt.Errorf("server not found: %s", id)
	}

	return v, nil
}

// GetByServerAddr returns server by UDP/RCON address
func (s *TrackingServersStore) GetByServerAddr(ctx context.Context, addr string) (trackingserver.TrackingServer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byAddr[addr]
	if !ok {
		return trackingserver.TrackingServer{}, fmt.Errorf("server not found by addr: %s", addr)
	}

	v, ok := s.byID[id]
	if !ok {
		return trackingserver.TrackingServer{}, fmt.Errorf("inconsistent state for addr: %s", addr)
	}

	return v, nil
}

// Upsert inserts or updates server
func (s *TrackingServersStore) Upsert(ctx context.Context, server trackingserver.TrackingServer) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// clean old index if server already exists
	if old, ok := s.byID[server.ID]; ok {
		delete(s.byAddr, old.Addr)
	}

	s.byID[server.ID] = server
	s.byAddr[server.Addr] = server.ID
}

// Remove deletes server by ID
func (s *TrackingServersStore) Remove(ctx context.Context, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.byID[id]
	if ok {
		delete(s.byAddr, v.Addr)
	}

	delete(s.byID, id)
}

// Enabled returns only active servers
func (s *TrackingServersStore) Enabled(ctx context.Context) []trackingserver.TrackingServer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]trackingserver.TrackingServer, 0)

	for _, v := range s.byID {
		if v.Enabled {
			out = append(out, v)
		}
	}

	return out
}
