package client

// LogForwarderErrorType - Error log type
type LogForwarderErrorType struct {
	ClientIp      bool `json:"client_ip,omitempty"`
	UpstreamProto bool `json:"upstream_proto,omitempty"`
	UpstreamUri   bool `json:"upstream_uri,omitempty"`
	UpstreamPort  bool `json:"upstream_port,omitempty"`
	UpstreamIp    bool `json:"upstream_ip,omitempty"`
	DomainName    bool `json:"domain_name,omitempty"`
	HttpVersion   bool `json:"http_version,omitempty"`
	RequestMethod bool `json:"request_method,omitempty"`
	RequestUri    bool `json:"request_uri,omitempty"`
	RealTimestamp bool `json:"real_timestamp,omitempty"`
	IsoTimestamp  bool `json:"iso_timestamp,omitempty"`
	ErrorMessage  bool `json:"error_message,omitempty"`
	PopSite       bool `json:"pop_site,omitempty"`
	RequestId     bool `json:"request_id,omitempty"`
}
