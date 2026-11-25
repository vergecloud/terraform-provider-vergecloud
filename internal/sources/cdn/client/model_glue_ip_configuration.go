package client

// GlueIpConfiguration - GlueIpConfiguration struct
type GlueIpConfiguration struct {
	Mode  string       `json:"mode,omitempty"`
	Items []GlueIpPair `json:"items,omitempty"`
}
