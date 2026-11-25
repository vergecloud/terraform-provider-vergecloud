package client

// StatusCodeReportCharts - Status code time-series flattened into a list of points keyed by response class (2xx/3xx/4xx/5xx).
type StatusCodeReportCharts struct {
	StatusCode []StatusCodeReportChartsStatusCodeInner `json:"status_code,omitempty"`
}
