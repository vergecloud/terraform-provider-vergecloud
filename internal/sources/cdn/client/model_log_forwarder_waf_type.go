package client

// LogForwarderWafType - Waf log type
type LogForwarderWafType struct {
	Product       bool `json:"product,omitempty"`
	Timestamp     bool `json:"timestamp,omitempty"`
	IsoTimestamp  bool `json:"iso_timestamp,omitempty"`
	RemoteAddress bool `json:"remote_address,omitempty"`
	Domain        bool `json:"domain,omitempty"`
	Data          bool `json:"data,omitempty"`
	Uuid          bool `json:"uuid,omitempty"`
}
