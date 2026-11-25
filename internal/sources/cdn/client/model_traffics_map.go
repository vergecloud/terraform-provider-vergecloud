package client

// TrafficsMap - TrafficsMap struct
type TrafficsMap struct {
	Statistics []CountryStatistics `json:"statistics,omitempty"`
	Charts     TrafficsMapCharts   `json:"charts,omitempty"`
	Lists      []CountryList       `json:"lists,omitempty"`
}
