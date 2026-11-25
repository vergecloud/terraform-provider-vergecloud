package client

// WafRuleset - WafRuleset struct
type WafRuleset struct {
	Id    string                 `json:"id,omitempty"`
	Name  string                 `json:"name,omitempty"`
	Rules []WafRulesetRulesInner `json:"rules,omitempty"`
}
