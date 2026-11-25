package client

// LogForwarderDataFields - LogForwarderDataFields struct
type LogForwarderDataFields struct {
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
	Product        bool `json:"product,omitempty"`
	RemoteAddress  bool `json:"remote_address,omitempty"`
	Data           bool `json:"data,omitempty"`
	Uuid           bool `json:"uuid,omitempty"`
	Record         bool `json:"record,omitempty"`
	Type           bool `json:"type,omitempty"`
	ResponseCode   bool `json:"response_code,omitempty"`
	ProcessTime    bool `json:"process_time,omitempty"`
	ClientIp       bool `json:"client_ip,omitempty"`
	UpstreamProto  bool `json:"upstream_proto,omitempty"`
	UpstreamUri    bool `json:"upstream_uri,omitempty"`
	UpstreamPort   bool `json:"upstream_port,omitempty"`
	UpstreamIp     bool `json:"upstream_ip,omitempty"`
	DomainName     bool `json:"domain_name,omitempty"`
	HttpVersion    bool `json:"http_version,omitempty"`
	RequestMethod  bool `json:"request_method,omitempty"`
	RequestUri     bool `json:"request_uri,omitempty"`
	RealTimestamp  bool `json:"real_timestamp,omitempty"`
	ErrorMessage   bool `json:"error_message,omitempty"`
	PopSite        bool `json:"pop_site,omitempty"`
	TotalTime      bool `json:"total_time,omitempty"`
	General        bool `json:"general,omitempty"`
	Firewall       bool `json:"firewall,omitempty"`
	Proxy          bool `json:"proxy,omitempty"`
	DnsResolver    bool `json:"dns_resolver,omitempty"`
	Ddos           bool `json:"ddos,omitempty"`
	Ratelimit      bool `json:"ratelimit,omitempty"`
	Waf            bool `json:"waf,omitempty"`
}
