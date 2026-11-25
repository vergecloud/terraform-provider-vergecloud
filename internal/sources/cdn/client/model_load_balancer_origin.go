package client

// LoadBalancerOrigin - LoadBalancerOrigin struct
type LoadBalancerOrigin struct {
	Id                string `json:"id,omitempty"`
	Name              string `json:"name,omitempty"`
	HealthCheckStatus string `json:"health_check_status,omitempty"`
	Status            bool   `json:"status,omitempty"`
	Address           string `json:"address,omitempty"`
	Port              int32  `json:"port,omitempty"`
	Weight            int32  `json:"weight,omitempty"`
	Protocol          string `json:"protocol,omitempty"`
	HostHeader        string `json:"host_header,omitempty"`
	CreatedAt         string `json:"created_at,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
}
