package client

// AccelerationResponse - AccelerationResponse struct
type AccelerationResponse struct {
	Message string       `json:"message,omitempty"`
	Data    Acceleration `json:"data,omitempty"`
}
