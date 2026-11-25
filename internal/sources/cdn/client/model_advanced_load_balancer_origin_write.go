package client

// AdvancedLoadBalancerOriginWrite - AdvancedLoadBalancerOriginWrite struct
type AdvancedLoadBalancerOriginWrite struct {
	Id               string `json:"id,omitempty"`
	Address          string `json:"address"`
	Port             int32  `json:"port,omitempty"`
	ConfiguredWeight int32  `json:"configured_weight"`
}
