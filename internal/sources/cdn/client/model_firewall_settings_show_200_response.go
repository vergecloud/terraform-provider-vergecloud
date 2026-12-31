package client

// FirewallSettingsShow200Response - FirewallSettingsShow200Response struct
type FirewallSettingsShow200Response struct {
	Message string               `json:"message,omitempty"`
	Data    FirewallSettingsView `json:"data,omitempty"`
}
