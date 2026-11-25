package client

// RateLimitRuleView - RateLimitRuleView struct
type RateLimitRuleView struct {
	Id             string                 `json:"id,omitempty"`
	Action         string                 `json:"action,omitempty"`
	IsEnabled      bool                   `json:"is_enabled,omitempty"`
	UrlPattern     string                 `json:"url_pattern,omitempty"`
	Description    string                 `json:"description,omitempty"`
	ExcludeSources []string               `json:"exclude_sources,omitempty"`
	Rate           int32                  `json:"rate,omitempty"`
	Burst          int32                  `json:"burst,omitempty"`
	BlockDuration  int32                  `json:"block_duration,omitempty"`
	TimeDuration   int32                  `json:"time_duration,omitempty"`
	AllowedMethods []string               `json:"allowed_methods,omitempty"`
	ActionDetails  map[string]interface{} `json:"action_details,omitempty"`
}
