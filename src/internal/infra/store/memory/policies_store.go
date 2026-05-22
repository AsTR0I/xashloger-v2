package memory

import (
	"errors"
	"fmt"
	"sync"

	policies_domain "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/policies"
)

var (
	ErrPolicyNotFound = errors.New("policy not found")
	ErrPolicyExists   = errors.New("policy already exists")
)

type PolicyStore struct {
	mu       sync.RWMutex
	policies []policies_domain.Policy
}

func NewPolicyStore() *PolicyStore {
	return &PolicyStore{
		policies: []policies_domain.Policy{
			{
				ID:             "1",
				From:           "1001",
				To:             "555",
				Action:         policies_domain.ActionRedirect,
				RedirectTarget: "sip:999@redirect.local",
			},
		},
	}
}

func (s *PolicyStore) Match(from, to string) (*policies_domain.Policy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.policies {
		if p.From == from && p.To == to {
			copy := p
			return &copy, true
		}
	}

	return nil, false
}

func (s *PolicyStore) Add(policy policies_domain.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, p := range s.policies {
		if p.ID == policy.ID {
			return fmt.Errorf("%w: %s", ErrPolicyExists, policy.ID)
		}
	}

	s.policies = append(s.policies, policy)

	return nil
}

func (s *PolicyStore) Update(policy policies_domain.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, p := range s.policies {
		if p.ID == policy.ID {
			s.policies[i] = policy
			return nil
		}
	}

	return fmt.Errorf("%w: %s", ErrPolicyNotFound, policy.ID)
}

func (s *PolicyStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, p := range s.policies {
		if p.ID == id {
			s.policies = append(
				s.policies[:i],
				s.policies[i+1:]...,
			)

			return nil
		}
	}

	return fmt.Errorf("%w: %s", ErrPolicyNotFound, id)
}

func (s *PolicyStore) List() []policies_domain.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]policies_domain.Policy, len(s.policies))
	copy(out, s.policies)

	return out
}

func (s *PolicyStore) Show(id string) (*policies_domain.Policy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.policies {
		if p.ID == id {
			copy := p
			return &copy, true
		}
	}

	return nil, false
}

func (s *PolicyStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.policies = nil
}
