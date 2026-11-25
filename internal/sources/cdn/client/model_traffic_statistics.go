package client

// TrafficStatistics - TrafficStatistics struct
type TrafficStatistics struct {
	Traffics TrafficStatisticsTraffics `json:"traffics,omitempty"`
	Requests TrafficStatisticsTraffics `json:"requests,omitempty"`
}
