package client

// AdvancedLoadBalancerDnsRecordWrite - AdvancedLoadBalancerDnsRecordWrite struct
type AdvancedLoadBalancerDnsRecordWrite struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name"`
	Ttl  int32  `json:"ttl,omitempty"`
}
