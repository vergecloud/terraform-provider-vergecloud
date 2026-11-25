package client

// WafRulesIndex200Response - WafRulesIndex200Response struct
type WafRulesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []WafRuleResponse      `json:"data,omitempty"`
}
