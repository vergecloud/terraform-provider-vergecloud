package client

// DdosSettings - DdosSettings struct
type DdosSettings struct {
	IsEnabled      bool          `json:"is_enabled,omitempty"`
	ProtectionMode string        `json:"protection_mode,omitempty"`
	CaptchaService string        `json:"captcha_service,omitempty"`
	SiteKey        string        `json:"site_key,omitempty"`
	SecretKey      string        `json:"secret_key,omitempty"`
	Ttl            int32         `json:"ttl,omitempty"`
	HttpsOnly      bool          `json:"https_only,omitempty"`
	Preflight      DdosPreflight `json:"preflight,omitempty"`
}
