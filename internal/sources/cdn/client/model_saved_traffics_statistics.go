package client

// SavedTrafficsStatistics - SavedTrafficsStatistics struct
type SavedTrafficsStatistics struct {
	Request SavedTrafficsBreakdown `json:"request,omitempty"`
	Traffic SavedTrafficsBreakdown `json:"traffic,omitempty"`
}
