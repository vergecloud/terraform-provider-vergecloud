package client

// ErrorLogChart - ErrorLogChart struct
type ErrorLogChart struct {
	Statistics ErrorLogChartStatistics `json:"statistics,omitempty"`
	Charts     ErrorLogChartCharts     `json:"charts,omitempty"`
}
