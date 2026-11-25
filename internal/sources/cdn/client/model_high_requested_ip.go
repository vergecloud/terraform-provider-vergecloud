package client

// HighRequestedIp - HighRequestedIp struct
type HighRequestedIp struct {
	Ip           HighRequestedIpIp `json:"ip,omitempty"`
	RequestCount int64             `json:"request_count,omitempty"`
}
