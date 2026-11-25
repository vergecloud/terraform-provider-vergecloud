package client

// Visitors - Visitors struct
type Visitors struct {
	Statistics VisitorsStatistics `json:"statistics,omitempty"`
	Charts     VisitorsCharts     `json:"charts,omitempty"`
}
