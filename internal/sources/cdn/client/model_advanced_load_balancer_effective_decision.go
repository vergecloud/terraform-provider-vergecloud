package client

// AdvancedLoadBalancerEffectiveDecision - Live serving snapshot nested on show/store/update. Never persisted. Graph fields such as steering_mode, answer_mode, records, health, and configured weights live on the parent AdvancedLoadBalancer. Pool and origin `traffic_percent` values are shares of total published traffic. Serving origin percents sum to 100. A reserved fallback or failed pool is omitted.
type AdvancedLoadBalancerEffectiveDecision struct {
	CalculatedAt string                                                 `json:"calculated_at,omitempty"`
	TrafficState string                                                 `json:"traffic_state,omitempty"`
	Pools        []AdvancedLoadBalancerEffectiveDecisionPoolsInner      `json:"pools,omitempty"`
	DnsAnswers   []AdvancedLoadBalancerEffectiveDecisionDnsAnswersInner `json:"dns_answers,omitempty"`
}
