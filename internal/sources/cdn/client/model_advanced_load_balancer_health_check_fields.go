package client

// AdvancedLoadBalancerHealthCheckFields - AdvancedLoadBalancerHealthCheckFields struct
type AdvancedLoadBalancerHealthCheckFields struct {
	Protocol           string                                                 `json:"protocol,omitempty"`
	AgreementRule      string                                                 `json:"agreement_rule,omitempty"`
	IntervalMs         int32                                                  `json:"interval_ms,omitempty"`
	Notify             bool                                                   `json:"notify,omitempty"`
	NotificationEmails []string                                               `json:"notification_emails,omitempty"`
	CheckZones         []AdvancedLoadBalancerHealthCheckFieldsCheckZonesInner `json:"check_zones,omitempty"`
	Probe              AdvancedLoadBalancerHealthCheckFieldsProbe             `json:"probe,omitempty"`
}
