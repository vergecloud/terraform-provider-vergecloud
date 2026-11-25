package client

// RateLimitRule - RateLimitRule struct
type RateLimitRule struct {
	Id             string          `json:"id,omitempty"`
	Action         string          `json:"action,omitempty"`
	IsEnabled      bool            `json:"is_enabled,omitempty"`
	UrlPattern     string          `json:"url_pattern"`
	Description    string          `json:"description,omitempty"`
	ExcludeSources []string        `json:"exclude_sources,omitempty"`
	Rate           int32           `json:"rate"`
	Burst          int32           `json:"burst,omitempty"`
	BlockDuration  int32           `json:"block_duration,omitempty"`
	TimeDuration   int32           `json:"time_duration"`
	AllowedMethods []string        `json:"allowed_methods,omitempty"`
	ActionDetails  ChallengeAction `json:"action_details,omitempty"`
}
