package client

// AnameRecordValue - AnameRecordValue struct
type AnameRecordValue struct {
	Location   string `json:"location"`
	HostHeader string `json:"host_header"`
	Port       int32  `json:"port,omitempty"`
}
