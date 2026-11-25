package client

// CustomerDomainResponse - CustomerDomainResponse struct
type CustomerDomainResponse struct {
	Message string         `json:"message,omitempty"`
	Data    CustomerDomain `json:"data,omitempty"`
}
