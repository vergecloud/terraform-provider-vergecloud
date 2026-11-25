package client

// AdvancedLoadBalancerDetail - AdvancedLoadBalancerDetail struct
type AdvancedLoadBalancerDetail struct {
	Id                string                                `json:"id,omitempty"`
	Name              string                                `json:"name,omitempty"`
	Description       string                                `json:"description,omitempty"`
	SteeringMode      string                                `json:"steering_mode,omitempty"`
	AnswerMode        string                                `json:"answer_mode,omitempty"`
	RecordType        string                                `json:"record_type,omitempty"`
	FallbackPoolId    string                                `json:"fallback_pool_id,omitempty"`
	Records           []AdvancedLoadBalancerDnsRecord       `json:"records,omitempty"`
	Pools             []AdvancedLoadBalancerPool            `json:"pools,omitempty"`
	CreatedAt         string                                `json:"created_at,omitempty"`
	UpdatedAt         string                                `json:"updated_at,omitempty"`
	EffectiveDecision AdvancedLoadBalancerEffectiveDecision `json:"effective_decision,omitempty"`
}
