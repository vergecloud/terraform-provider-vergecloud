package client

// FirewallSettings - FirewallSettings struct
type FirewallSettings struct {
	IsEnabled            bool                  `json:"is_enabled,omitempty"`
	DefaultAction        string                `json:"default_action,omitempty"`
	VerifySni            bool                  `json:"verify_sni,omitempty"`
	SkipGlobalWhitelist  bool                  `json:"skip_global_whitelist,omitempty"`
	SkipGlobalFirewall   bool                  `json:"skip_global_firewall,omitempty"`
	DefaultActionDetails FirewallActionDetails `json:"default_action_details,omitempty"`
}
