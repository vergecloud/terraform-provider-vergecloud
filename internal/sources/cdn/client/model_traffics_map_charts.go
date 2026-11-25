package client

// TrafficsMapCharts - TrafficsMapCharts struct
type TrafficsMapCharts struct {
	Requests map[string]CountryRequestChart `json:"requests,omitempty"`
	Traffics map[string]CountryTrafficChart `json:"traffics,omitempty"`
}
