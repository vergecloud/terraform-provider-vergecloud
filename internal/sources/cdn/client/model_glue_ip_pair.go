package client

// GlueIpPair - GlueIpPair struct
type GlueIpPair struct {
	Slot int32  `json:"slot,omitempty"`
	Ipv4 string `json:"ipv4,omitempty"`
	Ipv6 string `json:"ipv6,omitempty"`
}
