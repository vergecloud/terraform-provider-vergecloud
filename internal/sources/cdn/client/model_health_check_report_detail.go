package client

// HealthCheckReportDetail - HealthCheckReportDetail struct
type HealthCheckReportDetail struct {
	Date     string `json:"date,omitempty"`
	Zone     string `json:"zone,omitempty"`
	Upstream string `json:"upstream,omitempty"`
	Status   bool   `json:"status,omitempty"`
	Message  string `json:"message,omitempty"`
}
