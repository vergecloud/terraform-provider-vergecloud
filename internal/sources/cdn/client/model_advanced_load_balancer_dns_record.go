package client

// AdvancedLoadBalancerDnsRecord - AdvancedLoadBalancerDnsRecord struct
type AdvancedLoadBalancerDnsRecord struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Ttl  int32  `json:"ttl,omitempty"`
}
