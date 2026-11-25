package client

// LoadBalancerOriginStore - LoadBalancerOriginStore struct
type LoadBalancerOriginStore struct {
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	Status     bool   `json:"status"`
	Address    string `json:"address"`
	Port       int32  `json:"port"`
	Weight     int32  `json:"weight"`
	Protocol   string `json:"protocol"`
	HostHeader string `json:"host_header,omitempty"`
}
