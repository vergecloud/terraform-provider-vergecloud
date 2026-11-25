package client

// CnameRecordValue - CnameRecordValue struct
type CnameRecordValue struct {
	Host       string `json:"host"`
	HostHeader string `json:"host_header"`
	Port       int32  `json:"port,omitempty"`
}
