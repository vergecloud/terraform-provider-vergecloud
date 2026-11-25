package client

// HealthCheck - HealthCheck struct
type HealthCheck struct {
	Id                  string                   `json:"id,omitempty"`
	Name                string                   `json:"name,omitempty"`
	Description         string                   `json:"description,omitempty"`
	Origin              string                   `json:"origin,omitempty"`
	OriginType          string                   `json:"origin_type,omitempty"`
	Upstreams           []string                 `json:"upstreams,omitempty"`
	Interval            int32                    `json:"interval,omitempty"`
	Threshold           int32                    `json:"threshold,omitempty"`
	Type                string                   `json:"type,omitempty"`
	Status              bool                     `json:"status,omitempty"`
	Retries             int32                    `json:"retries,omitempty"`
	Zones               []HealthCheckZone        `json:"zones,omitempty"`
	MonitoringUpdatedAt string                   `json:"monitoring_updated_at,omitempty"`
	RequestConfig       HealthCheckRequestConfig `json:"request_config,omitempty"`
}
