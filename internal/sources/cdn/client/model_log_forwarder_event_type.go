package client

// LogForwarderEventType - Event log type
type LogForwarderEventType struct {
	Domain         bool `json:"domain,omitempty"`
	Uuid           bool `json:"uuid,omitempty"`
	Timestamp      bool `json:"timestamp,omitempty"`
	IsoTimestamp   bool `json:"iso_timestamp,omitempty"`
	Method         bool `json:"method,omitempty"`
	Scheme         bool `json:"scheme,omitempty"`
	Ip             bool `json:"ip,omitempty"`
	Country        bool `json:"country,omitempty"`
	Status         bool `json:"status,omitempty"`
	ServerIp       bool `json:"server_ip,omitempty"`
	ServerPort     bool `json:"server_port,omitempty"`
	Uri            bool `json:"uri,omitempty"`
	QueryString    bool `json:"query_string,omitempty"`
	TlsFingerprint bool `json:"tls_fingerprint,omitempty"`
	TotalTime      bool `json:"total_time,omitempty"`
	General        bool `json:"general,omitempty"`
	Firewall       bool `json:"firewall,omitempty"`
	Proxy          bool `json:"proxy,omitempty"`
	DnsResolver    bool `json:"dns_resolver,omitempty"`
	Ddos           bool `json:"ddos,omitempty"`
	Ratelimit      bool `json:"ratelimit,omitempty"`
	Waf            bool `json:"waf,omitempty"`
}
