package client

// LoadBalancerRegion - LoadBalancerRegion struct
type LoadBalancerRegion struct {
	Id     string `json:"id,omitempty"`
	Region string `json:"region,omitempty"`
	Name   string `json:"name,omitempty" validate:"regexp=^[A-Za-z]{3}$"`
}
