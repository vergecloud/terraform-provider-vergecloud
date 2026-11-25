package client

// TransportLayerProxyResponse - TransportLayerProxyResponse struct
type TransportLayerProxyResponse struct {
	Message string              `json:"message,omitempty"`
	Data    TransportLayerProxy `json:"data,omitempty"`
}
