package client

// AdvancedLoadBalancerPool - AdvancedLoadBalancerPool struct
type AdvancedLoadBalancerPool struct {
	Id                   string                          `json:"id,omitempty"`
	Name                 string                          `json:"name,omitempty"`
	Description          string                          `json:"description,omitempty"`
	Priority             int32                           `json:"priority,omitempty"`
	Weight               int32                           `json:"weight,omitempty"`
	Threshold            int32                           `json:"threshold,omitempty"`
	IsFallback           bool                            `json:"is_fallback,omitempty"`
	HealthEnforced       bool                            `json:"health_enforced,omitempty"`
	Available            bool                            `json:"available,omitempty"`
	TrafficEligible      bool                            `json:"traffic_eligible,omitempty"`
	HealthStatus         string                          `json:"health_status,omitempty"`
	UnhealthyOriginCount int32                           `json:"unhealthy_origin_count,omitempty"`
	ThresholdReached     bool                            `json:"threshold_reached,omitempty"`
	SelectedForTraffic   bool                            `json:"selected_for_traffic,omitempty"`
	Origins              []AdvancedLoadBalancerOrigin    `json:"origins,omitempty"`
	HealthCheck          AdvancedLoadBalancerHealthCheck `json:"health_check,omitempty"`
	CreatedAt            string                          `json:"created_at,omitempty"`
	UpdatedAt            string                          `json:"updated_at,omitempty"`
}
