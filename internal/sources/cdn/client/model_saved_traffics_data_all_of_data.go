package client

// SavedTrafficsDataAllOfData - SavedTrafficsDataAllOfData struct
type SavedTrafficsDataAllOfData struct {
	Statistics SavedTrafficsStatistics `json:"statistics,omitempty"`
	Charts     SavedTrafficsCharts     `json:"charts,omitempty"`
}
