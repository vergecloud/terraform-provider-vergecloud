package client

// LoadBalancerPoolStoreWithOrigin - LoadBalancerPoolStoreWithOrigin struct
type LoadBalancerPoolStoreWithOrigin struct {
	Id                   string                    `json:"id,omitempty"`
	Name                 string                    `json:"name"`
	Description          string                    `json:"description,omitempty"`
	Status               bool                      `json:"status"`
	Priority             int32                     `json:"priority,omitempty"`
	Method               string                    `json:"method"`
	GrpcStatus           bool                      `json:"grpc_status,omitempty"`
	Keepalive            string                    `json:"keepalive"`
	NextUpstreamTcp      string                    `json:"next_upstream_tcp"`
	NextUpstreamTcpCodes NextUpstreamTcpCodes      `json:"next_upstream_tcp_codes,omitempty"`
	Regions              []string                  `json:"regions,omitempty"`
	Origins              []LoadBalancerOriginStore `json:"origins,omitempty"`
}
