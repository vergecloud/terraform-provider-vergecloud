package client

// LogForwarderAccessLogType - Access log type
type LogForwarderAccessLogType struct {
	Method         bool `json:"method,omitempty"`
	Scheme         bool `json:"scheme,omitempty"`
	Domain         bool `json:"domain,omitempty"`
	Uri            bool `json:"uri,omitempty"`
	QueryString    bool `json:"query_string,omitempty"`
	Referer        bool `json:"referer,omitempty"`
	Ip             bool `json:"ip,omitempty"`
	Ua             bool `json:"ua,omitempty"`
	Country        bool `json:"country,omitempty"`
	Asn            bool `json:"asn,omitempty"`
	NodeId         bool `json:"node_id,omitempty"`
	ContentType    bool `json:"content_type,omitempty"`
	Status         bool `json:"status,omitempty"`
	ServerIp       bool `json:"server_ip,omitempty"`
	ServerPort     bool `json:"server_port,omitempty"`
	BytesSent      bool `json:"bytes_sent,omitempty"`
	BytesReceived  bool `json:"bytes_received,omitempty"`
	UpstreamTime   bool `json:"upstream_time,omitempty"`
	Cache          bool `json:"cache,omitempty"`
	RequestId      bool `json:"request_id,omitempty"`
	Timestamp      bool `json:"timestamp,omitempty"`
	IsoTimestamp   bool `json:"iso_timestamp,omitempty"`
	TlsFingerprint bool `json:"tls_fingerprint,omitempty"`
	UpstreamAddr   bool `json:"upstream_addr,omitempty"`
}
