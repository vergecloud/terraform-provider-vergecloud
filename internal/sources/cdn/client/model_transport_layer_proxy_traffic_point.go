package client

// TransportLayerProxyTrafficPoint - TransportLayerProxyTrafficPoint struct
type TransportLayerProxyTrafficPoint struct {
	Date        string `json:"date"`
	BytesOut    int64  `json:"bytes_out"`
	BytesIn     int64  `json:"bytes_in"`
	Connections int64  `json:"connections"`
	Total       int64  `json:"total"`
}
