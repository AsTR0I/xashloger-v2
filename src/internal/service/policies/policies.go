package policies

import (
	"log/slog"

	policies_domain "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/policies"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/port"
)

type Service struct {
	store  port.PolicyStore
	logger *slog.Logger
}

func New(
	store port.PolicyStore,
	logger *slog.Logger,
) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

func (p *Service) Match(
	from string,
	to string,
) (*policies_domain.Policy, bool) {
	policy, found := p.store.Match(from, to)

	if found {
		p.logger.Debug(
			"policy matched",
			slog.String("policy_id", policy.ID),
			slog.String("from", from),
			slog.String("to", to),
			slog.String("action", string(policy.Action)),
		)
	} else {
		p.logger.Debug(
			"policy not found",
			slog.String("from", from),
			slog.String("to", to),
		)
	}

	return policy, found
}

func (p *Service) Add(
	policy policies_domain.Policy,
) error {
	err := p.store.Add(policy)
	if err != nil {
		p.logger.Error(
			"failed to add policy",
			slog.String("policy_id", policy.ID),
			slog.String("error", err.Error()),
		)

		return err
	}

	p.logger.Info(
		"policy added",
		slog.String("policy_id", policy.ID),
		slog.String("from", policy.From),
		slog.String("to", policy.To),
		slog.String("action", string(policy.Action)),
	)

	return nil
}

func (p *Service) Update(
	policy policies_domain.Policy,
) error {
	err := p.store.Update(policy)
	if err != nil {
		p.logger.Error(
			"failed to update policy",
			slog.String("policy_id", policy.ID),
			slog.String("error", err.Error()),
		)

		return err
	}

	p.logger.Info(
		"policy updated",
		slog.String("policy_id", policy.ID),
	)

	return nil
}

func (p *Service) Delete(id string) error {
	err := p.store.Delete(id)
	if err != nil {
		p.logger.Error(
			"failed to delete policy",
			slog.String("policy_id", id),
			slog.String("error", err.Error()),
		)

		return err
	}

	p.logger.Info(
		"policy deleted",
		slog.String("policy_id", id),
	)

	return nil
}

func (p *Service) Show(id string) (*policies_domain.Policy, bool) {
	policy, found := p.store.Show(id)

	if found {
		p.logger.Debug(
			"policy found",
			slog.String("policy_id", policy.ID),
		)
	} else {
		p.logger.Debug(
			"policy not found",
			slog.String("policy_id", id),
		)
	}

	return policy, found
}

func (p *Service) List() []policies_domain.Policy {
	return p.store.List()
}

func (p *Service) Clear() {
	p.logger.Warn("all policies cleared")

	p.store.Clear()
}
