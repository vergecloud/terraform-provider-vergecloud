package client

// WafPackageDetails - WafPackageDetails struct
type WafPackageDetails struct {
	Id               string                 `json:"id,omitempty"`
	Name             string                 `json:"name,omitempty"`
	Provider         WafPackageProvider     `json:"provider,omitempty"`
	ParamsSchema     map[string]interface{} `json:"params_schema,omitempty"`
	DisabledRules    []string               `json:"disabled_rules,omitempty"`
	DisabledRulesets []string               `json:"disabled_rulesets,omitempty"`
	Rulesets         []WafRuleset           `json:"rulesets,omitempty"`
}
