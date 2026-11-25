package client

// HealthChecksRegionsIndex200Response - HealthChecksRegionsIndex200Response struct
type HealthChecksRegionsIndex200Response struct {
	Message string                `json:"message,omitempty"`
	Data    []HealthCheckZoneName `json:"data,omitempty"`
}
