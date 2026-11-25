package client

// DnsSecStatus - DnsSecStatus struct
type DnsSecStatus struct {
	Enable bool `json:"enable"`
	Rotate bool `json:"rotate,omitempty"`
}
