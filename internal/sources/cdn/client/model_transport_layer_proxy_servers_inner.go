package client

// TransportLayerProxyServersInner - TransportLayerProxyServersInner struct
type TransportLayerProxyServersInner struct {
	Address string `json:"address,omitempty"`
	Port    int32  `json:"port,omitempty"`
	Weight  int32  `json:"weight,omitempty"`
	Check   string `json:"check,omitempty"`
	Fall    int32  `json:"fall,omitempty"`
	Inter   int32  `json:"inter,omitempty"`
	Rise    int32  `json:"rise,omitempty"`
}
