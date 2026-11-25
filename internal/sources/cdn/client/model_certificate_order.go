package client

// CertificateOrder - CertificateOrder struct
type CertificateOrder struct {
	Id          string     `json:"id,omitempty"`
	OrderId     string     `json:"order_id,omitempty"`
	Status      string     `json:"status,omitempty"`
	DomainNames []string   `json:"domain_names,omitempty"`
	Errors      SslProblem `json:"errors,omitempty"`
	ExpiryDate  string     `json:"expiry_date,omitempty"`
	CreatedAt   string     `json:"created_at,omitempty"`
	UpdatedAt   string     `json:"updated_at,omitempty"`
}
