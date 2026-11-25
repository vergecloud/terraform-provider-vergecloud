package client

// ActiveHealthCheckReportsDetails200Response - ActiveHealthCheckReportsDetails200Response struct
type ActiveHealthCheckReportsDetails200Response struct {
	Links PaginatedResponseLinks    `json:"links,omitempty"`
	Meta  PaginatedResponseMeta     `json:"meta,omitempty"`
	Data  []HealthCheckReportDetail `json:"data,omitempty"`
}
