package client

// DomainsStore422Response - DomainsStore422Response struct
type DomainsStore422Response struct {
	Status  bool     `json:"status,omitempty"`
	Message string   `json:"message,omitempty"`
	Details []string `json:"details,omitempty"`
}
