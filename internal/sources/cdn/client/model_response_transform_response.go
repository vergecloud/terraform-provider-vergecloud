package client

// ResponseTransformResponse - ResponseTransformResponse struct
type ResponseTransformResponse struct {
	Message string            `json:"message,omitempty"`
	Data    ResponseTransform `json:"data,omitempty"`
}
