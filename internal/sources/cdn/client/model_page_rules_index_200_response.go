package client

// PageRulesIndex200Response - PageRulesIndex200Response struct
type PageRulesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []PageRuleSummary      `json:"data,omitempty"`
}
