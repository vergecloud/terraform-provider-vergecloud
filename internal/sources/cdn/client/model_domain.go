package client

// Domain - Domain struct
type Domain struct {
	Id                string             `json:"id,omitempty"`
	AccountId         string             `json:"account_id,omitempty"`
	UserId            string             `json:"user_id,omitempty"`
	Domain            string             `json:"domain,omitempty"`
	Name              string             `json:"name,omitempty"`
	NsKeys            []string           `json:"ns_keys,omitempty"`
	CustomNsLimit     int32              `json:"custom_ns_limit,omitempty"`
	CurrentNs         []string           `json:"current_ns,omitempty"`
	CnameTarget       string             `json:"cname_target,omitempty"`
	CustomCname       string             `json:"custom_cname,omitempty"`
	Type              string             `json:"type,omitempty"`
	Status            string             `json:"status,omitempty"`
	DnsCloud          bool               `json:"dns_cloud,omitempty"`
	Restriction       []string           `json:"restriction,omitempty"`
	Transfer          DomainTransferData `json:"transfer,omitempty"`
	FingerprintStatus bool               `json:"fingerprint_status,omitempty"`
	CreatedAt         string             `json:"created_at,omitempty"`
	UpdatedAt         string             `json:"updated_at,omitempty"`
}
