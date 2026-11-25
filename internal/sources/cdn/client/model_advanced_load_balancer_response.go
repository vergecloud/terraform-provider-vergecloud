package client

// AdvancedLoadBalancerResponse - AdvancedLoadBalancerResponse struct
type AdvancedLoadBalancerResponse struct {
	Message string                     `json:"message,omitempty"`
	Data    AdvancedLoadBalancerDetail `json:"data,omitempty"`
}
