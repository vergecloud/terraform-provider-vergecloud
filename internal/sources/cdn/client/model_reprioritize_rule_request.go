package client

// ReprioritizeRuleRequest - ReprioritizeRuleRequest struct
type ReprioritizeRuleRequest struct {
	RuleId       string `json:"rule_id"`
	AfterRuleId  string `json:"after_rule_id,omitempty"`
	BeforeRuleId string `json:"before_rule_id,omitempty"`
}
