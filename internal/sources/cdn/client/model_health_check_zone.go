package client

// HealthCheckZone - HealthCheckZone struct
type HealthCheckZone struct {
	Id              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	TranslatedName  string `json:"translated_name,omitempty"`
	MonitoringLevel string `json:"monitoring_level,omitempty"`
}
