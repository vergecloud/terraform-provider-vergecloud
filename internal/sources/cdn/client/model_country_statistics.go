package client

// CountryStatistics - CountryStatistics struct
type CountryStatistics struct {
	Country  string `json:"country,omitempty"`
	Requests int64  `json:"requests,omitempty"`
	Traffics int64  `json:"traffics,omitempty"`
}
