package port

import policies_domain "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/policies"

type PolicyStore interface {
	Match(from, to string) (*policies_domain.Policy, bool)
	Add(policy policies_domain.Policy) error
	Update(policy policies_domain.Policy) error
	Delete(id string) error
	Show(id string) (*policies_domain.Policy, bool)
	List() []policies_domain.Policy
	Clear()
}
