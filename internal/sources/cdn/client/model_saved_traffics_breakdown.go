package client

// SavedTrafficsBreakdown - Aggregate breakdown of cache outcomes for a request/traffic section.
type SavedTrafficsBreakdown struct {
	Saved  float64 `json:"saved"`
	Bypass float64 `json:"bypass"`
	Miss   float64 `json:"miss"`
	Total  float64 `json:"total"`
}
