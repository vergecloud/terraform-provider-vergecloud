package client

// SslCertShow200Response - SslCertShow200Response struct
type SslCertShow200Response struct {
	Message string                          `json:"message,omitempty"`
	Data    SslCertShow200ResponseAllOfData `json:"data,omitempty"`
}
