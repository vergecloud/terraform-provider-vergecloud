package client

// HealthCheckResponse - HealthCheckResponse struct
type HealthCheckResponse struct {
	Message string          `json:"message,omitempty"`
	Data    HealthCheckView `json:"data,omitempty"`
}
