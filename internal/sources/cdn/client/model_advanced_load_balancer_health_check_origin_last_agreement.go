package client

// AdvancedLoadBalancerHealthCheckOriginLastAgreement - AdvancedLoadBalancerHealthCheckOriginLastAgreement struct
type AdvancedLoadBalancerHealthCheckOriginLastAgreement struct {
	Rule   string `json:"rule,omitempty"`
	Voters int32  `json:"voters,omitempty"`
	Pass   int32  `json:"pass,omitempty"`
	Fail   int32  `json:"fail,omitempty"`
	NoData int32  `json:"no_data,omitempty"`
	Quorum int32  `json:"quorum,omitempty"`
	Output string `json:"output,omitempty"`
}
