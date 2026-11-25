package client

// LoadBalancerPoolStoreWithoutOrigin - LoadBalancerPoolStoreWithoutOrigin struct
type LoadBalancerPoolStoreWithoutOrigin struct {
	Id                   string               `json:"id,omitempty"`
	Name                 string               `json:"name,omitempty"`
	Description          string               `json:"description,omitempty"`
	Status               bool                 `json:"status,omitempty"`
	Priority             int32                `json:"priority,omitempty"`
	Method               string               `json:"method,omitempty"`
	GrpcStatus           bool                 `json:"grpc_status,omitempty"`
	Keepalive            string               `json:"keepalive,omitempty"`
	NextUpstreamTcp      string               `json:"next_upstream_tcp,omitempty"`
	NextUpstreamTcpCodes NextUpstreamTcpCodes `json:"next_upstream_tcp_codes,omitempty"`
	Regions              []string             `json:"regions,omitempty"`
}
