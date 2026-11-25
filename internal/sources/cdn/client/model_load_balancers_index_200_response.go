package client

// LoadBalancersIndex200Response - LoadBalancersIndex200Response struct
type LoadBalancersIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []LoadBalancer         `json:"data,omitempty"`
}
