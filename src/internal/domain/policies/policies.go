package policies

type PolicyAction string

const (
	ActionRedirect PolicyAction = "redirect"
	ActionReject   PolicyAction = "reject"
)

type Policy struct {
	ID     string       `json:"id"`
	From   string       `json:"from"`
	To     string       `json:"to"`
	Action PolicyAction `json:"action"`

	RedirectTarget string `json:"redirect_target"`
}
