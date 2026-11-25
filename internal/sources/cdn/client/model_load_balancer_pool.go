package client

// LoadBalancerPool - LoadBalancerPool struct
type LoadBalancerPool struct {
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
	Regions              []LoadBalancerRegion `json:"regions,omitempty"`
	Origins              []LoadBalancerOrigin `json:"origins,omitempty"`
	MonitoringStatus     MonitoringStatus     `json:"monitoring_status,omitempty"`
	HealthCheck          HealthCheck          `json:"health_check,omitempty"`
	CreatedAt            string               `json:"created_at,omitempty"`
	UpdatedAt            string               `json:"updated_at,omitempty"`
}
