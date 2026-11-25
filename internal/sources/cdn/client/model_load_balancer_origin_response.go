package client

// LoadBalancerOriginResponse - LoadBalancerOriginResponse struct
type LoadBalancerOriginResponse struct {
	Message string             `json:"message,omitempty"`
	Data    LoadBalancerOrigin `json:"data,omitempty"`
}
