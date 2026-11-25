package client

// FirewallRulesIndex200Response - FirewallRulesIndex200Response struct
type FirewallRulesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []FirewallRuleView     `json:"data,omitempty"`
}
