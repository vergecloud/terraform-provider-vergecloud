package client

// AdvancedLoadBalancerHealthStatusHistory - AdvancedLoadBalancerHealthStatusHistory struct
type AdvancedLoadBalancerHealthStatusHistory struct {
	Id              string                 `json:"id,omitempty"`
	PoolId          string                 `json:"pool_id,omitempty"`
	SubjectType     string                 `json:"subject_type,omitempty"`
	SubjectId       string                 `json:"subject_id,omitempty"`
	Source          string                 `json:"source,omitempty"`
	EventType       string                 `json:"event_type,omitempty"`
	Category        string                 `json:"category,omitempty"`
	TrafficAffected bool                   `json:"traffic_affected,omitempty"`
	FromStatus      string                 `json:"from_status,omitempty"`
	ToStatus        string                 `json:"to_status,omitempty"`
	Details         map[string]interface{} `json:"details,omitempty"`
	OccurredAt      string                 `json:"occurred_at,omitempty"`
	CreatedAt       string                 `json:"created_at,omitempty"`
}
