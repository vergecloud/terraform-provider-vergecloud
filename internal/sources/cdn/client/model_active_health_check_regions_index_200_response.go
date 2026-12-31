package client

// ActiveHealthCheckRegionsIndex200Response - ActiveHealthCheckRegionsIndex200Response struct
type ActiveHealthCheckRegionsIndex200Response struct {
	Message string                `json:"message,omitempty"`
	Data    []HealthCheckZoneName `json:"data,omitempty"`
}
