package client

// CustomerDomain - A customer domain (CNAME-setup) attached to a provider domain.
type CustomerDomain struct {
	Id                    string                       `json:"id,omitempty"`
	Name                  string                       `json:"name,omitempty"`
	Domain                string                       `json:"domain,omitempty"`
	Status                string                       `json:"status,omitempty"`
	CertificateStatus     string                       `json:"certificate_status,omitempty"`
	CertificateExpiryDate string                       `json:"certificate_expiry_date,omitempty"`
	Type                  string                       `json:"type,omitempty"`
	ProviderDomain        CustomerDomainProviderDomain `json:"provider_domain,omitempty"`
	CnameTarget           string                       `json:"cname_target,omitempty"`
	Upstream              string                       `json:"upstream,omitempty"`
	Protocol              string                       `json:"protocol,omitempty"`
	Ssl                   Ssl                          `json:"ssl,omitempty"`
	CreatedAt             string                       `json:"created_at,omitempty"`
	UpdatedAt             string                       `json:"updated_at,omitempty"`
}
