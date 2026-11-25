package client

// LoadBalancerSetting - LoadBalancerSetting struct
type LoadBalancerSetting struct {
	Method               string               `json:"method,omitempty"`
	NextUpstreamTcp      string               `json:"next_upstream_tcp,omitempty"`
	NextUpstreamTcpCodes NextUpstreamTcpCodes `json:"next_upstream_tcp_codes,omitempty"`
	Protocol             string               `json:"protocol,omitempty"`
	GrpcStatus           bool                 `json:"grpc_status,omitempty"`
	Keepalive            string               `json:"keepalive,omitempty"`
	MaxFails             float32              `json:"max_fails,omitempty"`
	FailTimeout          string               `json:"fail_timeout,omitempty"`
}
