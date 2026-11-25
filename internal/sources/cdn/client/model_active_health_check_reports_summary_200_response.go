package client

// ActiveHealthCheckReportsSummary200Response - ActiveHealthCheckReportsSummary200Response struct
type ActiveHealthCheckReportsSummary200Response struct {
	Message string                     `json:"message,omitempty"`
	Data    []HealthCheckReportSummary `json:"data,omitempty"`
}
