package client

// CustomerDomainsIndex200Response - CustomerDomainsIndex200Response struct
type CustomerDomainsIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []CustomerDomain       `json:"data,omitempty"`
}
