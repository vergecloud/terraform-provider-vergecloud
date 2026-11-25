package client

// SslCertIndex200Response - SslCertIndex200Response struct
type SslCertIndex200Response struct {
	Message string        `json:"message,omitempty"`
	Data    []Certificate `json:"data,omitempty"`
}
