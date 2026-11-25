package client

// AdvancedLoadBalancerEffectiveDecisionPoolsInner - AdvancedLoadBalancerEffectiveDecisionPoolsInner struct
type AdvancedLoadBalancerEffectiveDecisionPoolsInner struct {
	Id             string                                                        `json:"id"`
	TrafficPercent float32                                                       `json:"traffic_percent"`
	Origins        []AdvancedLoadBalancerEffectiveDecisionPoolsInnerOriginsInner `json:"origins"`
}
