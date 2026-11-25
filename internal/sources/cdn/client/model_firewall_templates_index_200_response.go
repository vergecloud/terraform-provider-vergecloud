package client

// FirewallTemplatesIndex200Response - FirewallTemplatesIndex200Response struct
type FirewallTemplatesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []FirewallTemplate     `json:"data,omitempty"`
}
