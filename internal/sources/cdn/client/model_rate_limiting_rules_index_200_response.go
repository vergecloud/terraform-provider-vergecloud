package client

// RateLimitingRulesIndex200Response - RateLimitingRulesIndex200Response struct
type RateLimitingRulesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []RateLimitRuleView    `json:"data,omitempty"`
}
