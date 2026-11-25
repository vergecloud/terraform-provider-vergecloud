package client

// AggregatedReportsChartsResponse - AggregatedReportsChartsResponse struct
type AggregatedReportsChartsResponse struct {
	Title      string                                       `json:"title,omitempty"`
	Categories []string                                     `json:"categories,omitempty"`
	Series     []AggregatedReportsChartsResponseSeriesInner `json:"series,omitempty"`
}
