package client

// LoadBalancerStore - LoadBalancerStore struct
type LoadBalancerStore struct {
	Name        string `json:"name" validate:"regexp=^[A-Za-z0-9-]+$"`
	Description string `json:"description,omitempty"`
	Status      bool   `json:"status"`
	TimeSlice   string `json:"time_slice,omitempty"`
	Method      string `json:"method"`
}
