package client

// ImageResizeResponse - ImageResizeResponse struct
type ImageResizeResponse struct {
	Message string      `json:"message,omitempty"`
	Data    ImageResize `json:"data,omitempty"`
}
