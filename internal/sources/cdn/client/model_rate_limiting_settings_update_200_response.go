package client

// RateLimitingSettingsUpdate200Response - RateLimitingSettingsUpdate200Response struct
type RateLimitingSettingsUpdate200Response struct {
	Message string            `json:"message,omitempty"`
	Data    RateLimitSettings `json:"data,omitempty"`
}
