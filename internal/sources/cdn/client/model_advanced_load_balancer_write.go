package client

// AdvancedLoadBalancerWrite - Create and full-replacement body. Child `id` fields are prohibited on create. On PUT they are optional: present IDs must already belong to this ALB. Limits are 20 managed names, 20 pools, 50 origins per pool, and 100 origins total. Every pool needs at least one origin with `configured_weight > 0`, unique origin addresses, unique priorities, and unique pool names. `fallback_pool_id` is read-only and must not be sent. Designate at most one fallback with `pools[].is_fallback`. On create, omitted or false means no fallback. On PUT, omit `is_fallback` on the currently designated pool to keep it; send `false` on that pool to clear it. A fallback requires at least one other normal pool. `threshold` must be between 1 and the count of positive-weight origins in that pool. Wildcard DNS names are rejected.
type AdvancedLoadBalancerWrite struct {
	Name         string                               `json:"name"`
	Description  string                               `json:"description,omitempty"`
	SteeringMode string                               `json:"steering_mode"`
	AnswerMode   string                               `json:"answer_mode"`
	RecordType   string                               `json:"record_type"`
	Records      []AdvancedLoadBalancerDnsRecordWrite `json:"records"`
	Pools        []AdvancedLoadBalancerPoolWrite      `json:"pools"`
}
