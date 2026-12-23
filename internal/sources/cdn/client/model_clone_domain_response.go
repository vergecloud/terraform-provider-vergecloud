package client

// CloneDomainResponse - CloneDomainResponse struct
type CloneDomainResponse struct {
	Message string            `json:"message,omitempty"`
	Data    CloneDomainResult `json:"data,omitempty"`
}
