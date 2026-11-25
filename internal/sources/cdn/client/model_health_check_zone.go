package client

// HealthCheckZone - HealthCheckZone struct
type HealthCheckZone struct {
	Id              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	MonitoringLevel string `json:"monitoring_level,omitempty"`
}
