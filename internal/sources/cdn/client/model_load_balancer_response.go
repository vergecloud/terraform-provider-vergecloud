package client

// LoadBalancerResponse - LoadBalancerResponse struct
type LoadBalancerResponse struct {
	Message string       `json:"message,omitempty"`
	Data    LoadBalancer `json:"data,omitempty"`
}
