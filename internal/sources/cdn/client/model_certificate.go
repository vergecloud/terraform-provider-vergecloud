package client

// Certificate - Certificate struct
type Certificate struct {
	Id          string   `json:"id,omitempty"`
	Type        string   `json:"type,omitempty"`
	Active      bool     `json:"active,omitempty"`
	KeyType     string   `json:"key_type,omitempty"`
	DomainNames []string `json:"domain_names,omitempty"`
	Issuer      string   `json:"issuer,omitempty"`
	IsRevoked   bool     `json:"is_revoked,omitempty"`
	ExpiryDate  string   `json:"expiry_date,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}
