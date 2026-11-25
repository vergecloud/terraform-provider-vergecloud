package client

// DynamicFieldResponse - DynamicFieldResponse struct
type DynamicFieldResponse struct {
	Message string       `json:"message,omitempty"`
	Data    DynamicField `json:"data,omitempty"`
}
