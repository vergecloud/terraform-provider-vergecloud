package client

// TrafficChartPoint - A single flattened data point in a traffic time-series.
type TrafficChartPoint struct {
	Date   string `json:"date"`
	Total  int64  `json:"total"`
	Saved  int64  `json:"saved"`
	Bypass int64  `json:"bypass"`
	Miss   int64  `json:"miss"`
}
