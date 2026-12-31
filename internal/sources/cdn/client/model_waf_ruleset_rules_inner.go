package client

// WafRulesetRulesInner - WafRulesetRulesInner struct
type WafRulesetRulesInner struct {
	Id     string                 `json:"id,omitempty"`
	Name   string                 `json:"name,omitempty"`
	Params map[string]interface{} `json:"params,omitempty"`
	Locked bool                   `json:"locked,omitempty"`
}
