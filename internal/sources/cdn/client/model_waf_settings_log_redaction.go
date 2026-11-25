package client

// WafSettingsLogRedaction - The LogRedaction configuration is used to control which parts of the Web Application Firewall (WAF) logs are redacted (hidden or replaced) to protect sensitive information.
type WafSettingsLogRedaction struct {
	Cookies           []string `json:"cookies,omitempty"`
	Headers           []string `json:"headers,omitempty"`
	AllHeaders        bool     `json:"all_headers,omitempty"`
	Body              bool     `json:"body,omitempty"`
	Records           bool     `json:"records,omitempty"`
	ReplacementString string   `json:"replacement_string,omitempty"`
}
