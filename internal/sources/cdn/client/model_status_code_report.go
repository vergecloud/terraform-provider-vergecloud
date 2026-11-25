package client

// StatusCodeReport - StatusCodeReport struct
type StatusCodeReport struct {
	Statistics StatusCodeReportStatistics `json:"statistics,omitempty"`
	Charts     StatusCodeReportCharts     `json:"charts,omitempty"`
}
