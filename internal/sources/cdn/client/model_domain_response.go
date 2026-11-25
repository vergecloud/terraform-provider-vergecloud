package client

// DomainResponse - DomainResponse struct
type DomainResponse struct {
	Message string `json:"message,omitempty"`
	Data    Domain `json:"data,omitempty"`
}
