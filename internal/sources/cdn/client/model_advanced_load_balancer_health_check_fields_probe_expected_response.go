package client

// AdvancedLoadBalancerHealthCheckFieldsProbeExpectedResponse - AdvancedLoadBalancerHealthCheckFieldsProbeExpectedResponse struct
type AdvancedLoadBalancerHealthCheckFieldsProbeExpectedResponse struct {
	StatusCodes []int32                `json:"status_codes,omitempty"`
	Headers     map[string]interface{} `json:"headers,omitempty"`
	Body        string                 `json:"body,omitempty"`
}
