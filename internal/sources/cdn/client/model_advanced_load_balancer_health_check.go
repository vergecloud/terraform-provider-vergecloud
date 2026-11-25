package client

// AdvancedLoadBalancerHealthCheck - AdvancedLoadBalancerHealthCheck struct
type AdvancedLoadBalancerHealthCheck struct {
	Protocol             string                                              `json:"protocol,omitempty"`
	Probe                AdvancedLoadBalancerHealthCheckProbe                `json:"probe,omitempty"`
	AgreementRule        string                                              `json:"agreement_rule,omitempty"`
	IntervalMs           int32                                               `json:"interval_ms,omitempty"`
	CheckZones           []AdvancedLoadBalancerHealthCheckCheckZonesInner    `json:"check_zones,omitempty"`
	PoolStatus           string                                              `json:"pool_status,omitempty"`
	HealthEnforced       bool                                                `json:"health_enforced,omitempty"`
	UnhealthyOriginCount int32                                               `json:"unhealthy_origin_count,omitempty"`
	Threshold            int32                                               `json:"threshold,omitempty"`
	Origins              []AdvancedLoadBalancerHealthCheckOrigin             `json:"origins,omitempty"`
	Notify               bool                                                `json:"notify,omitempty"`
	NotificationEmails   AdvancedLoadBalancerHealthCheckNotificationEmails   `json:"notification_emails,omitempty"`
	DeliveryPrecondition AdvancedLoadBalancerHealthCheckDeliveryPrecondition `json:"delivery_precondition,omitempty"`
	CreatedAt            string                                              `json:"created_at,omitempty"`
	UpdatedAt            string                                              `json:"updated_at,omitempty"`
}
