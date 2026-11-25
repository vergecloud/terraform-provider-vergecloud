package client

// AdvancedLoadBalancerHealthCheckUpdate - AdvancedLoadBalancerHealthCheckUpdate struct
type AdvancedLoadBalancerHealthCheckUpdate struct {
	Protocol           string                                                 `json:"protocol"`
	AgreementRule      string                                                 `json:"agreement_rule"`
	IntervalMs         int32                                                  `json:"interval_ms"`
	Notify             bool                                                   `json:"notify"`
	NotificationEmails []string                                               `json:"notification_emails,omitempty"`
	CheckZones         []AdvancedLoadBalancerHealthCheckFieldsCheckZonesInner `json:"check_zones"`
	Probe              AdvancedLoadBalancerHealthCheckFieldsProbe             `json:"probe,omitempty"`
}
