package client

// FirewallRuleResponse - FirewallRuleResponse struct
type FirewallRuleResponse struct {
	Message string           `json:"message,omitempty"`
	Data    FirewallRuleView `json:"data,omitempty"`
}
