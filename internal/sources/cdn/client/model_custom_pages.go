package client

// CustomPages - CustomPages struct
type CustomPages struct {
	UnderConstruction CustomPage `json:"under_construction,omitempty"`
	FirewallError     CustomPage `json:"firewall_error,omitempty"`
	WafProtection     CustomPage `json:"waf_protection,omitempty"`
	RateLimitExceeded CustomPage `json:"rate_limit_exceeded,omitempty"`
	SecureLinkExpired CustomPage `json:"secure_link_expired,omitempty"`
	SecureLinkInvalid CustomPage `json:"secure_link_invalid,omitempty"`
	Error500          CustomPage `json:"error_500,omitempty"`
	DdosJs            CustomPage `json:"ddos_js,omitempty"`
	DdosCaptcha       CustomPage `json:"ddos_captcha,omitempty"`
}
