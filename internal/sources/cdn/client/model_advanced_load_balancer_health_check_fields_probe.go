package client

// AdvancedLoadBalancerHealthCheckFieldsProbe - AdvancedLoadBalancerHealthCheckFieldsProbe struct
type AdvancedLoadBalancerHealthCheckFieldsProbe struct {
	Port             int32                                                      `json:"port"`
	Method           string                                                     `json:"method,omitempty"`
	Path             string                                                     `json:"path,omitempty"`
	Host             string                                                     `json:"host,omitempty"`
	TimeoutMs        int32                                                      `json:"timeout_ms"`
	RetryCount       int32                                                      `json:"retry_count"`
	Headers          map[string]string                                          `json:"headers,omitempty"`
	ExpectedResponse AdvancedLoadBalancerHealthCheckFieldsProbeExpectedResponse `json:"expected_response,omitempty"`
	FollowRedirects  bool                                                       `json:"follow_redirects,omitempty"`
	AllowInsecure    bool                                                       `json:"allow_insecure,omitempty"`
}
