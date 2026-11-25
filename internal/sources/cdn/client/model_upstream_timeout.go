package client

// UpstreamTimeout - UpstreamTimeout struct
type UpstreamTimeout struct {
	ConnectTimeout int32 `json:"connect_timeout,omitempty"`
	ReadTimeout    int32 `json:"read_timeout,omitempty"`
	SendTimeout    int32 `json:"send_timeout,omitempty"`
}
