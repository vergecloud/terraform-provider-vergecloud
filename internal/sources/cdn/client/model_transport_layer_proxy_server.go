package client

// TransportLayerProxyServer - TransportLayerProxyServer struct
type TransportLayerProxyServer struct {
	Address string `json:"address"`
	Port    int32  `json:"port"`
	Weight  int32  `json:"weight"`
	Check   string `json:"check"`
	Fall    int32  `json:"fall,omitempty"`
	Inter   int32  `json:"inter,omitempty"`
	Rise    int32  `json:"rise,omitempty"`
}
