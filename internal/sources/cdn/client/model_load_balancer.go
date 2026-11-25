package client

// LoadBalancer - LoadBalancer struct
type LoadBalancer struct {
	Id          string             `json:"id,omitempty"`
	Name        string             `json:"name,omitempty" validate:"regexp=^[A-Za-z0-9-]+$"`
	Description string             `json:"description,omitempty"`
	Status      bool               `json:"status,omitempty"`
	Method      string             `json:"method,omitempty"`
	TimeSlice   string             `json:"time_slice,omitempty"`
	Pools       []LoadBalancerPool `json:"pools,omitempty"`
	CreatedAt   string             `json:"created_at,omitempty"`
	UpdatedAt   string             `json:"updated_at,omitempty"`
}
