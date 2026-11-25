package client

// CustomerDomainUpdate - CustomerDomainUpdate struct
type CustomerDomainUpdate struct {
	Upstream string                 `json:"upstream,omitempty"`
	Protocol string                 `json:"protocol,omitempty"`
	Ssl      CustomerDomainSslInput `json:"ssl,omitempty"`
}
