package client

// ResponseTime - Server-side response time time-series flattened into {date, total} points.
type ResponseTime struct {
	Charts ResponseTimeCharts `json:"charts,omitempty"`
}
