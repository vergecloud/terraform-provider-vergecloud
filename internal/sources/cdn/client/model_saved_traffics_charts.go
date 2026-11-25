package client

// SavedTrafficsCharts - SavedTrafficsCharts struct
type SavedTrafficsCharts struct {
	Request SavedTrafficsBreakdown `json:"request,omitempty"`
	Traffic SavedTrafficsBreakdown `json:"traffic,omitempty"`
}
