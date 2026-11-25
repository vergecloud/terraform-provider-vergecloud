package client

// HealthCheckReportSummary - HealthCheckReportSummary struct
type HealthCheckReportSummary struct {
	Zone    string                           `json:"zone,omitempty"`
	Status  bool                             `json:"status,omitempty"`
	Total   int32                            `json:"total,omitempty"`
	Failed  int32                            `json:"failed,omitempty"`
	Details []HealthCheckReportSummaryDetail `json:"details,omitempty"`
}
