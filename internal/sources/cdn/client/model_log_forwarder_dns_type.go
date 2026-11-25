package client

// LogForwarderDnsType - Dns log type
type LogForwarderDnsType struct {
	Timestamp    bool `json:"timestamp,omitempty"`
	IsoTimestamp bool `json:"iso_timestamp,omitempty"`
	Record       bool `json:"record,omitempty"`
	Type         bool `json:"type,omitempty"`
	Ip           bool `json:"ip,omitempty"`
	Country      bool `json:"country,omitempty"`
	Asn          bool `json:"asn,omitempty"`
	ResponseCode bool `json:"response_code,omitempty"`
	ProcessTime  bool `json:"process_time,omitempty"`
}
