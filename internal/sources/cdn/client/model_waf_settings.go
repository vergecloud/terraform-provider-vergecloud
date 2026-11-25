package client

// WafSettings - WafSettings struct
type WafSettings struct {
	IsEnabled    bool                    `json:"is_enabled,omitempty"`
	Mode         string                  `json:"mode,omitempty"`
	LogRedaction WafSettingsLogRedaction `json:"log_redaction,omitempty"`
	Packages     []DomainWafPackage      `json:"packages,omitempty"`
}
