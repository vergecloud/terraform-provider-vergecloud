package client

// CustomerDomainSslInput - Writable subset of SSL settings for a customer domain.
type CustomerDomainSslInput struct {
	SslStatus          bool   `json:"ssl_status,omitempty"`
	FingerprintStatus  bool   `json:"fingerprint_status,omitempty"`
	HstsStatus         bool   `json:"hsts_status,omitempty"`
	HstsSubdomain      bool   `json:"hsts_subdomain,omitempty"`
	HstsPreload        bool   `json:"hsts_preload,omitempty"`
	HttpsRedirect      bool   `json:"https_redirect,omitempty"`
	ReplaceHttp        bool   `json:"replace_http,omitempty"`
	QuicStatus         bool   `json:"quic_status,omitempty"`
	TlsVersion         string `json:"tls_version,omitempty"`
	HstsMaxAge         string `json:"hsts_max_age,omitempty"`
	CertificateKeyType string `json:"certificate_key_type,omitempty"`
}
