package client

// DnsRecordGenericObjectValue - DnsRecordGenericObjectValue struct
type DnsRecordGenericObjectValue struct {
	Id                     string                 `json:"id,omitempty"`
	Name                   string                 `json:"name,omitempty"`
	Ttl                    int32                  `json:"ttl,omitempty"`
	Cloud                  bool                   `json:"cloud,omitempty"`
	UpstreamHttps          string                 `json:"upstream_https,omitempty"`
	IpFilterMode           DnsRecordIpFilterMode  `json:"ip_filter_mode,omitempty"`
	IsProtected            bool                   `json:"is_protected,omitempty"`
	Usage                  []string               `json:"usage,omitempty"`
	AdvancedLoadBalancerId string                 `json:"advanced_load_balancer_id,omitempty"`
	CreatedAt              string                 `json:"created_at,omitempty"`
	UpdatedAt              string                 `json:"updated_at,omitempty"`
	Value                  map[string]interface{} `json:"value,omitempty"`
	Type                   string                 `json:"type,omitempty"`
}
