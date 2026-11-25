package client

// FirewallTemplateMeta - Free-form presentational metadata managed by the admin (icon, color, and any additional keys). Always returned as an object; may be empty.
type FirewallTemplateMeta struct {
	Icon  string `json:"icon,omitempty"`
	Color string `json:"color,omitempty"`
}
