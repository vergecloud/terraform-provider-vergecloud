package client

// HealthCheckRequestConfig - HealthCheckRequestConfig struct
type HealthCheckRequestConfig struct {
	Method           string                       `json:"method"`
	Port             int32                        `json:"port"`
	Path             string                       `json:"path"`
	AllowInsecure    bool                         `json:"allow_insecure"`
	ExpectedResponse ExpectedResponse             `json:"expected_response"`
	Headers          map[string]string            `json:"headers"`
	SentHeaders      []HttpConfigSentHeadersInner `json:"sent_headers"`
	FollowRedirects  bool                         `json:"follow_redirects,omitempty"`
	Timeout          int32                        `json:"timeout"`
}
