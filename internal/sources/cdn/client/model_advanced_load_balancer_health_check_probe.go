package client

// AdvancedLoadBalancerHealthCheckProbe - Secrets redacted. Request headers are `{configured:true}`; expected headers `{configured,alternatives}`; body `{configured,bytes}`. HTTP probes include `allow_insecure` (defaults to true when omitted).
type AdvancedLoadBalancerHealthCheckProbe struct {
	AllowInsecure bool `json:"allow_insecure,omitempty"`
}
