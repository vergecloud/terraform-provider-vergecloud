package client

// DnsRecordResponse - DnsRecordResponse struct
type DnsRecordResponse struct {
	Message string           `json:"message,omitempty"`
	Data    DnsRecordGeneric `json:"data,omitempty"`
}
