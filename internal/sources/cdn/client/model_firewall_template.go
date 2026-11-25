package client

// FirewallTemplate - FirewallTemplate struct
type FirewallTemplate struct {
	Id                string                        `json:"id"`
	Name              string                        `json:"name"`
	Description       string                        `json:"description,omitempty"`
	Category          string                        `json:"category"`
	RegularExpression string                        `json:"regular_expression"`
	Action            string                        `json:"action"`
	ActionDetails     FirewallTemplateActionDetails `json:"action_details"`
	Meta              FirewallTemplateMeta          `json:"meta"`
	Status            string                        `json:"status"`
}
