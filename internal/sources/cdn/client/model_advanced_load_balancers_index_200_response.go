package client

// AdvancedLoadBalancersIndex200Response - AdvancedLoadBalancersIndex200Response struct
type AdvancedLoadBalancersIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []AdvancedLoadBalancer `json:"data,omitempty"`
}
