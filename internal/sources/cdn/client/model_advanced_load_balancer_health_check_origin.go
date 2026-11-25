package client

// AdvancedLoadBalancerHealthCheckOrigin - AdvancedLoadBalancerHealthCheckOrigin struct
type AdvancedLoadBalancerHealthCheckOrigin struct {
	Id              string                                                `json:"id,omitempty"`
	Address         string                                                `json:"address,omitempty"`
	Status          string                                                `json:"status,omitempty"`
	VotingSet       []AdvancedLoadBalancerHealthCheckOriginVotingSetInner `json:"voting_set,omitempty"`
	LastAgreement   AdvancedLoadBalancerHealthCheckOriginLastAgreement    `json:"last_agreement,omitempty"`
	Details         string                                                `json:"details,omitempty"`
	CalculatedAt    string                                                `json:"calculated_at,omitempty"`
	StatusChangedAt string                                                `json:"status_changed_at,omitempty"`
	LastObservedAt  string                                                `json:"last_observed_at,omitempty"`
}
