package client

// VisitorsCharts - Time-series of visitors flattened into a list of {date, total} points.
type VisitorsCharts struct {
	Visitors []VisitorsChartsVisitorsInner `json:"visitors,omitempty"`
}
