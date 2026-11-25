package client

// TransportLayerProxyStore - TransportLayerProxyStore struct
type TransportLayerProxyStore struct {
	AppName               string                        `json:"app_name"`
	Description           string                        `json:"description,omitempty"`
	Domain                string                        `json:"domain"`
	Ip                    string                        `json:"ip,omitempty"`
	Port                  int32                         `json:"port,omitempty"`
	ProxyProtocol         string                        `json:"proxy_protocol"`
	BalanceAlgorithm      string                        `json:"balance_algorithm"`
	Servers               []TransportLayerProxyServer   `json:"servers,omitempty"`
	FirewallDefaultAction string                        `json:"firewall_default_action"`
	Firewalls             []TransportLayerProxyFirewall `json:"firewalls,omitempty"`
}
