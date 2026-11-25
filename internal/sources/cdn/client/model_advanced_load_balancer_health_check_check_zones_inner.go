package client

// AdvancedLoadBalancerHealthCheckCheckZonesInner - AdvancedLoadBalancerHealthCheckCheckZonesInner struct
type AdvancedLoadBalancerHealthCheckCheckZonesInner struct {
	ZoneId          string `json:"zone_id,omitempty"`
	Name            string `json:"name,omitempty"`
	Mode            string `json:"mode,omitempty"`
	Result          string `json:"result,omitempty"`
	LastObservedAt  string `json:"last_observed_at,omitempty"`
	StatusChangedAt string `json:"status_changed_at,omitempty"`
	HeldForSeconds  int32  `json:"held_for_seconds,omitempty"`
	Reason          string `json:"reason,omitempty"`
	RawStatus       int32  `json:"raw_status,omitempty"`
}
