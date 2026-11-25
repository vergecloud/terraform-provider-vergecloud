package client

// ErrorLogChartCharts - Error time-series flattened into a list of points. Each point contains the bucket date plus one numeric field per error message (the original series name) for that bucket.
type ErrorLogChartCharts struct {
	StatusCode []ErrorLogChartChartsStatusCodeInner `json:"status_code,omitempty"`
}
