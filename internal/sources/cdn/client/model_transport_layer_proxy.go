package client

// TransportLayerProxy - TransportLayerProxy struct
type TransportLayerProxy struct {
	Id                    string                              `json:"id,omitempty"`
	CreatedAt             string                              `json:"created_at,omitempty"`
	AppName               string                              `json:"app_name,omitempty"`
	Description           string                              `json:"description,omitempty"`
	Domain                string                              `json:"domain,omitempty"`
	Port                  int32                               `json:"port,omitempty"`
	Ip                    string                              `json:"ip,omitempty"`
	ProxyProtocol         string                              `json:"proxy_protocol,omitempty"`
	BalanceAlgorithm      string                              `json:"balance_algorithm,omitempty"`
	Servers               []TransportLayerProxyServersInner   `json:"servers,omitempty"`
	FirewallDefaultAction string                              `json:"firewall_default_action,omitempty"`
	Firewalls             []TransportLayerProxyFirewallsInner `json:"firewalls,omitempty"`
}
