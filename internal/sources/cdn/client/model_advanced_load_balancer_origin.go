package client

// AdvancedLoadBalancerOrigin - AdvancedLoadBalancerOrigin struct
type AdvancedLoadBalancerOrigin struct {
	Id                  string `json:"id,omitempty"`
	Address             string `json:"address,omitempty"`
	Port                int32  `json:"port,omitempty"`
	ConfiguredWeight    int32  `json:"configured_weight,omitempty"`
	HealthStatus        string `json:"health_status,omitempty"`
	ServingStatus       string `json:"serving_status,omitempty"`
	TrafficEligible     bool   `json:"traffic_eligible,omitempty"`
	SelectedForTraffic  bool   `json:"selected_for_traffic,omitempty"`
	SelectionReason     string `json:"selection_reason,omitempty"`
	MonitoringUpdatedAt string `json:"monitoring_updated_at,omitempty"`
	CreatedAt           string `json:"created_at,omitempty"`
	UpdatedAt           string `json:"updated_at,omitempty"`
}
