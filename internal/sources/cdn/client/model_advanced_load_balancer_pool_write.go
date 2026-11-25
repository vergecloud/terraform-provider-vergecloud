package client

// AdvancedLoadBalancerPoolWrite - AdvancedLoadBalancerPoolWrite struct
type AdvancedLoadBalancerPoolWrite struct {
	Id          string                            `json:"id,omitempty"`
	Name        string                            `json:"name"`
	Description string                            `json:"description,omitempty"`
	Priority    int32                             `json:"priority"`
	Weight      int32                             `json:"weight"`
	Threshold   int32                             `json:"threshold"`
	IsFallback  bool                              `json:"is_fallback,omitempty"`
	Origins     []AdvancedLoadBalancerOriginWrite `json:"origins"`
}
