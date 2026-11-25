package client

// TransportLayerProxyTrafficCharts - TLP traffic time-series flattened into a list of points.
type TransportLayerProxyTrafficCharts struct {
	Traffics []TransportLayerProxyTrafficPoint `json:"traffics,omitempty"`
}
