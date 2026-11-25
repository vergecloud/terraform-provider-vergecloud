package client

// DdosRulesIndex200Response - DdosRulesIndex200Response struct
type DdosRulesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []DdosRule             `json:"data,omitempty"`
}
