package client

// SslResponse - SslResponse struct
type SslResponse struct {
	Message string `json:"message,omitempty"`
	Data    Ssl    `json:"data,omitempty"`
}
