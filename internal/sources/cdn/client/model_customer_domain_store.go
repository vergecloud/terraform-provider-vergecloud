package client

// CustomerDomainStore - CustomerDomainStore struct
type CustomerDomainStore struct {
	Domain   string                 `json:"domain"`
	Upstream string                 `json:"upstream,omitempty"`
	Protocol string                 `json:"protocol,omitempty"`
	Ssl      CustomerDomainSslInput `json:"ssl,omitempty"`
}
