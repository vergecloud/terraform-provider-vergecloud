package client

// AdvancedLoadBalancerHealthCheckReport - A single current-key probe result proxied from the decisioner.
type AdvancedLoadBalancerHealthCheckReport struct {
	Id           string  `json:"id,omitempty"`
	Key          string  `json:"key,omitempty"`
	Region       string  `json:"region,omitempty"`
	UpstreamAddr string  `json:"upstream_addr,omitempty"`
	Time         string  `json:"time,omitempty"`
	Timestamp    int64   `json:"timestamp,omitempty"`
	ResponseTime float32 `json:"response_time,omitempty"`
	Status       int32   `json:"status,omitempty"`
	Type         int32   `json:"type,omitempty"`
	Body         string  `json:"body,omitempty"`
	Err          string  `json:"err,omitempty"`
}
