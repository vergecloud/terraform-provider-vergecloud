// Package models defines data structures for VergeCloud API responses and requests.
package models

import (
	"encoding/json"
	"time"
)

// Domain represents a domain in VergeCloud.
type Domain struct {
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name"`
	PlanLevel   int       `json:"plan_level,omitempty"`
	DomainType  string    `json:"domain_type,omitempty"`
	Status      string    `json:"status,omitempty"`
	NameServers []string  `json:"name_servers,omitempty"`
	IsActive    bool      `json:"is_active,omitempty"`
}

// UnmarshalJSON maps CDN API domain JSON (OpenAPI Domain) onto Domain.
// The API uses "type" for full/partial; older payloads may use "domain_type".
// Hostname may appear as "name" or deprecated "domain"; NS values may be "ns_keys".
func (d *Domain) UnmarshalJSON(b []byte) error {
	type domainAlias Domain

	aux := &struct {
		*domainAlias
		TypeField   string   `json:"type"`
		DomainField string   `json:"domain"`
		NsKeys      []string `json:"ns_keys"`
	}{
		domainAlias: (*domainAlias)(d),
	}

	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	if aux.TypeField != "" {
		d.DomainType = aux.TypeField
	}

	if d.Name == "" && aux.DomainField != "" {
		d.Name = aux.DomainField
	}

	if len(d.NameServers) == 0 && len(aux.NsKeys) > 0 {
		d.NameServers = aux.NsKeys
	}

	return nil
}
