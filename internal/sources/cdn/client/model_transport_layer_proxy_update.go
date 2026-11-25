package client

// TransportLayerProxyUpdate - TransportLayerProxyUpdate struct
type TransportLayerProxyUpdate struct {
	AppName               string                        `json:"app_name"`
	Description           string                        `json:"description,omitempty"`
	ProxyProtocol         string                        `json:"proxy_protocol"`
	BalanceAlgorithm      string                        `json:"balance_algorithm"`
	Servers               []TransportLayerProxyServer   `json:"servers,omitempty"`
	FirewallDefaultAction string                        `json:"firewall_default_action,omitempty"`
	Firewalls             []TransportLayerProxyFirewall `json:"firewalls,omitempty"`
}
