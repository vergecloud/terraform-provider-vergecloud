package client

// DomainStore - DomainStore struct
type DomainStore struct {
	Domain           string `json:"domain"`
	DomainType       string `json:"domain_type,omitempty"`
	ImportDnsRecords bool   `json:"import_dns_records,omitempty"`
}
