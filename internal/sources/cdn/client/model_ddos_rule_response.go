package client

// DdosRuleResponse - DdosRuleResponse struct
type DdosRuleResponse struct {
	Message string   `json:"message,omitempty"`
	Data    DdosRule `json:"data,omitempty"`
}
