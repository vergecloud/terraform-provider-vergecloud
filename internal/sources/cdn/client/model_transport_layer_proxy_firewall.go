package client

// TransportLayerProxyFirewall - TransportLayerProxyFirewall struct
type TransportLayerProxyFirewall struct {
	Access      string                   `json:"access,omitempty"`
	Name        string                   `json:"name,omitempty"`
	Description string                   `json:"description,omitempty"`
	Type        string                   `json:"type,omitempty"`
	Match       TransportLayerProxyMatch `json:"match,omitempty"`
	Active      bool                     `json:"active,omitempty"`
}
