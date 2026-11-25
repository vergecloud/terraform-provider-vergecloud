package client

// TransportLayerProxiesIndex200Response - TransportLayerProxiesIndex200Response struct
type TransportLayerProxiesIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []TransportLayerProxy  `json:"data,omitempty"`
}
