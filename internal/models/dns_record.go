// Package models defines data structures for VergeCloud API responses and requests.
package models

import (
	"encoding/json"
	"strings"
	"time"
)

// DNSRecord represents a DNS record in VergeCloud.
type DNSRecord struct {
	ID            string                `json:"id,omitempty"`
	Cloud         bool                  `json:"cloud"`
	CreatedAt     time.Time             `json:"created_at,omitempty"`
	IPFilterMode  DNSRecordIPFilterMode `json:"ip_filter_mode,omitempty"`
	IsProtected   bool                  `json:"is_protected,omitempty"`
	Name          string                `json:"name"`
	Ttl           int                   `json:"ttl"`
	UpdatedAt     time.Time             `json:"updated_at,omitempty"`
	UpstreamHTTPS string                `json:"upstream_https,omitempty"`
	Usage         []string              `json:"usage,omitempty"`
	Type          string                `json:"type"`
	Value         any                   `json:"value,omitempty"`
	Priority      int                   `json:"priority,omitempty"` // Derived from value for some types
	Port          int                   `json:"-"`                  // Virtual field for Terraform
	Weight        int                   `json:"-"`                  // Virtual field for Terraform
	Country       string                `json:"-"`                  // Virtual field for Terraform
	Content       string                `json:"-"`                  // Virtual field for Terraform
}

// UnmarshalJSON handles mapping the complex API value to flat fields for Terraform if needed.
//
//nolint:cyclop // flat wire decoding branches per record type
func (r *DNSRecord) UnmarshalJSON(b []byte) error {
	type alias DNSRecord
	aux := &struct {
		*alias
	}{
		alias: (*alias)(r),
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	// Helper to extract content from value based on type
	switch strings.ToLower(r.Type) {
	case "a", "aaaa":
		if vals, ok := r.Value.([]any); ok && len(vals) > 0 {
			if first, ok := vals[0].(map[string]any); ok {
				if ip, ok := first["ip"].(string); ok {
					r.Content = ip
				}
				if port, ok := first["port"].(float64); ok {
					r.Port = int(port)
				}
				if weight, ok := first["weight"].(float64); ok {
					r.Weight = int(weight)
				}
				if country, ok := first["country"].(string); ok {
					r.Country = country
				}
			}
		}
	case "cname", "aname", "ns", "ptr":
		if val, ok := r.Value.(map[string]any); ok {
			if host, ok := val["host"].(string); ok {
				r.Content = host
			} else if loc, ok := val["location"].(string); ok {
				r.Content = loc
			} else if domain, ok := val["domain"].(string); ok {
				r.Content = domain
			}
		}
	case "txt", "spf", "dkim":
		if val, ok := r.Value.(map[string]any); ok {
			if text, ok := val["text"].(string); ok {
				r.Content = text
			}
		}
	case "mx":
		if val, ok := r.Value.(map[string]any); ok {
			if host, ok := val["host"].(string); ok {
				r.Content = host
			}
			if prio, ok := val["priority"].(float64); ok {
				r.Priority = int(prio)
			}
		}
	}

	return nil
}

// DNSRecordIPFilterMode represents the IP filter mode configuration.
type DNSRecordIPFilterMode struct {
	Count     string `json:"count,omitempty"`      // "single", "multi"
	GeoFilter string `json:"geo_filter,omitempty"` // "none", "location", "country"
	Order     string `json:"order,omitempty"`      // "none", "weighted", "rr"
}

// CreateDNSRecordRequest represents the request to create a DNS record.
type CreateDNSRecordRequest struct {
	Cloud         bool                  `json:"cloud"`
	Name          string                `json:"name"`
	Type          string                `json:"type"`
	Ttl           int                   `json:"ttl"`
	Value         any                   `json:"value"`
	IPFilterMode  DNSRecordIPFilterMode `json:"ip_filter_mode"`
	UpstreamHTTPS string                `json:"upstream_https"`
}

// UpdateDNSRecordRequest represents the request to update a DNS record.
type UpdateDNSRecordRequest struct {
	Cloud         bool                  `json:"cloud"`
	Name          string                `json:"name,omitempty"`
	Type          string                `json:"type,omitempty"`
	Ttl           int                   `json:"ttl,omitempty"`
	Value         any                   `json:"value,omitempty"`
	IPFilterMode  DNSRecordIPFilterMode `json:"ip_filter_mode,omitempty"`
	UpstreamHTTPS string                `json:"upstream_https,omitempty"`
}
