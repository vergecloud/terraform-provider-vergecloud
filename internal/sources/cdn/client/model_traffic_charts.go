package client

// TrafficCharts - Time-series for requests and traffic, flattened into a list of points. Each point includes the bucket date and the corresponding values.
type TrafficCharts struct {
	Requests []TrafficChartPoint `json:"requests,omitempty"`
	Traffics []TrafficChartPoint `json:"traffics,omitempty"`
}
