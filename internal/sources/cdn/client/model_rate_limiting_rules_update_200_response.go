package client

// RateLimitingRulesUpdate200Response - RateLimitingRulesUpdate200Response struct
type RateLimitingRulesUpdate200Response struct {
	Message string            `json:"message,omitempty"`
	Data    RateLimitRuleView `json:"data,omitempty"`
}
