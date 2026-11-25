package client

// TrafficStatisticsTraffics - TrafficStatisticsTraffics struct
type TrafficStatisticsTraffics struct {
	Saved  int64  `json:"saved"`
	Bypass int64  `json:"bypass,omitempty"`
	Top    string `json:"top"`
	Total  int64  `json:"total"`
}
