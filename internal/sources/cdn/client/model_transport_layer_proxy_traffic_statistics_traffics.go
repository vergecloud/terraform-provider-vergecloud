package client

// TransportLayerProxyTrafficStatisticsTraffics - TransportLayerProxyTrafficStatisticsTraffics struct
type TransportLayerProxyTrafficStatisticsTraffics struct {
	BytesOut    int64  `json:"bytes_out"`
	BytesIn     int64  `json:"bytes_in"`
	Connections int64  `json:"connections"`
	Top         string `json:"top,omitempty"`
	Total       int64  `json:"total"`
}
