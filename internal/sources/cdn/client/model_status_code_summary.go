package client

// StatusCodeSummary - StatusCodeSummary struct
type StatusCodeSummary struct {
	Statistics map[string]interface{}  `json:"statistics,omitempty"`
	Charts     StatusCodeSummaryCharts `json:"charts,omitempty"`
}
