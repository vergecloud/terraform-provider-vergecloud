package client

// DnsSecUpdateResponse - DnsSecUpdateResponse struct
type DnsSecUpdateResponse struct {
	Message string `json:"message,omitempty"`
	Data    DnsSec `json:"data,omitempty"`
}
