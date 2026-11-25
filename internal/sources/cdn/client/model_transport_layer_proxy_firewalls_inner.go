package client

// TransportLayerProxyFirewallsInner - TransportLayerProxyFirewallsInner struct
type TransportLayerProxyFirewallsInner struct {
	Access      string                   `json:"access,omitempty"`
	Name        string                   `json:"name,omitempty"`
	Description string                   `json:"description,omitempty"`
	Type        string                   `json:"type,omitempty"`
	Match       TransportLayerProxyMatch `json:"match,omitempty"`
	Active      bool                     `json:"active,omitempty"`
}
