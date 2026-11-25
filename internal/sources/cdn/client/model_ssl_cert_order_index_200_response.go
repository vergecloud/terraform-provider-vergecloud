package client

// SslCertOrderIndex200Response - SslCertOrderIndex200Response struct
type SslCertOrderIndex200Response struct {
	Message string             `json:"message,omitempty"`
	Data    []CertificateOrder `json:"data,omitempty"`
}
