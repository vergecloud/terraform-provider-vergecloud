package client

// DnsSec - DnsSec struct
type DnsSec struct {
	Enabled bool   `json:"enabled,omitempty"`
	Ds      string `json:"ds,omitempty"`
}
