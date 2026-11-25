package client

// BaseFirewallSettings - BaseFirewallSettings struct
type BaseFirewallSettings struct {
	IsEnabled           bool   `json:"is_enabled,omitempty"`
	DefaultAction       string `json:"default_action,omitempty"`
	VerifySni           bool   `json:"verify_sni,omitempty"`
	SkipGlobalWhitelist bool   `json:"skip_global_whitelist,omitempty"`
	SkipGlobalFirewall  bool   `json:"skip_global_firewall,omitempty"`
}
