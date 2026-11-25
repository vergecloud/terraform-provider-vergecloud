package client

// SslUpdate - SslUpdate struct
type SslUpdate struct {
	FingerprintStatus  bool               `json:"fingerprint_status,omitempty"`
	SslStatus          bool               `json:"ssl_status,omitempty"`
	CertificateMode    string             `json:"certificate_mode,omitempty"`
	TlsVersion         string             `json:"tls_version,omitempty"`
	HstsStatus         bool               `json:"hsts_status,omitempty"`
	QuicStatus         bool               `json:"quic_status,omitempty"`
	VerifySni          bool               `json:"verify_sni,omitempty"`
	HstsMaxAge         string             `json:"hsts_max_age,omitempty"`
	HstsSubdomain      bool               `json:"hsts_subdomain,omitempty"`
	HstsPreload        bool               `json:"hsts_preload,omitempty"`
	HttpsRedirect      bool               `json:"https_redirect,omitempty"`
	ReplaceHttp        bool               `json:"replace_http,omitempty"`
	CertificateKeyType string             `json:"certificate_key_type,omitempty"`
	Certificates       []Certificate      `json:"certificates,omitempty"`
	Orders             []CertificateOrder `json:"orders,omitempty"`
	Certificate        string             `json:"certificate,omitempty"`
}
