package client

// SslCertIssue200Response - SslCertIssue200Response struct
type SslCertIssue200Response struct {
	Message string           `json:"message,omitempty"`
	Data    CertificateOrder `json:"data,omitempty"`
}
