package client

// WafRule - WafRule struct
type WafRule struct {
	Id          string                   `json:"id,omitempty"`
	UrlPattern  string                   `json:"url_pattern,omitempty"`
	Sources     []string                 `json:"sources,omitempty"`
	Action      string                   `json:"action,omitempty"`
	Description string                   `json:"description,omitempty"`
	IsEnabled   bool                     `json:"is_enabled,omitempty"`
	Exceptions  []WafRuleExceptionsInner `json:"exceptions,omitempty"`
}
