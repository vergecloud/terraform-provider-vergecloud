package client

// AccelerationUpdate - AccelerationUpdate struct
type AccelerationUpdate struct {
	Status     string   `json:"status,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
}
