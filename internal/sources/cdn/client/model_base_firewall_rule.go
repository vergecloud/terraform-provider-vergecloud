package client

// BaseFirewallRule - BaseFirewallRule struct
type BaseFirewallRule struct {
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	FilterExpr string `json:"filter_expr,omitempty"`
	Action     string `json:"action,omitempty"`
	Priority   int32  `json:"priority,omitempty"`
	IsEnabled  bool   `json:"is_enabled,omitempty"`
	Note       string `json:"note,omitempty"`
}
