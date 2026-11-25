package client

// FirewallRule - FirewallRule struct
type FirewallRule struct {
	Id            string                `json:"id,omitempty"`
	Name          string                `json:"name"`
	FilterExpr    string                `json:"filter_expr"`
	Action        string                `json:"action"`
	Priority      int32                 `json:"priority,omitempty"`
	IsEnabled     bool                  `json:"is_enabled,omitempty"`
	Note          string                `json:"note,omitempty"`
	ActionDetails FirewallActionDetails `json:"action_details,omitempty"`
}
