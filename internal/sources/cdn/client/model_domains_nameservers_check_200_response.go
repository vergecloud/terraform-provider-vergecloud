package client

// DomainsNameserversCheck200Response - DomainsNameserversCheck200Response struct
type DomainsNameserversCheck200Response struct {
	Message string   `json:"message,omitempty"`
	Data    NsDomain `json:"data,omitempty"`
}
