package client

// WafRuleResponse - WafRuleResponse struct
type WafRuleResponse struct {
	Message string        `json:"message,omitempty"`
	Data    WafRuleOutput `json:"data,omitempty"`
}
