package client

// LoadBalancerPoolResponse - LoadBalancerPoolResponse struct
type LoadBalancerPoolResponse struct {
	Message string           `json:"message,omitempty"`
	Data    LoadBalancerPool `json:"data,omitempty"`
}
