package client

// DomainsIndex200Response - DomainsIndex200Response struct
type DomainsIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []Domain               `json:"data,omitempty"`
}
