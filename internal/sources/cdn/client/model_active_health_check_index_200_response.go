package client

// ActiveHealthCheckIndex200Response - ActiveHealthCheckIndex200Response struct
type ActiveHealthCheckIndex200Response struct {
	Message string            `json:"message,omitempty"`
	Data    []HealthCheckView `json:"data,omitempty"`
}
