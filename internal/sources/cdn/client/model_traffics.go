package client

// Traffics - Traffics struct
type Traffics struct {
	Statistics TrafficStatistics `json:"statistics,omitempty"`
	Charts     TrafficCharts     `json:"charts,omitempty"`
}
