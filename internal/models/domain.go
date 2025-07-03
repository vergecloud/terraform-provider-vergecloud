// Package models defines data structures for VergeCloud API responses and requests.
package models

import "time"

// Domain represents a domain in VergeCloud
type Domain struct {
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name"`
	DomainType  string    `json:"domain_type,omitempty"`
	Status      string    `json:"status,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
	IsActive    bool      `json:"is_active,omitempty"`
	NameServers []string  `json:"name_servers,omitempty"`
}

// CreateDomainRequest represents the request to create a domain
type CreateDomainRequest struct {
	Domain     string `json:"domain"`
	DomainType string `json:"domain_type,omitempty"`
}

// DNSRecord represents a DNS record
type DNSRecord struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// CreateDNSRecordRequest represents the request to create a DNS record
type CreateDNSRecordRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// UpdateDNSRecordRequest represents the request to update a DNS record
type UpdateDNSRecordRequest struct {
	Name     string `json:"name,omitempty"`
	Type     string `json:"type,omitempty"`
	Content  string `json:"content,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// FirewallRule represents a firewall rule
type FirewallRule struct {
	ID            string                 `json:"id,omitempty"`
	Name          string                 `json:"name"`
	FilterExpr    string                 `json:"filter_expr"`
	Action        string                 `json:"action"`
	ActionDetails map[string]interface{} `json:"action_details,omitempty"`
	IsEnabled     bool                   `json:"is_enabled"`
	Priority      int                    `json:"priority,omitempty"`
	Note          string                 `json:"note,omitempty"`
}

// CreateFirewallRuleRequest represents the request to create a firewall rule
type CreateFirewallRuleRequest struct {
	Name          string                 `json:"name"`
	FilterExpr    string                 `json:"filter_expr"`
	Action        string                 `json:"action"`
	ActionDetails map[string]interface{} `json:"action_details,omitempty"`
	IsEnabled     bool                   `json:"is_enabled"`
	Priority      int                    `json:"priority,omitempty"`
	Note          string                 `json:"note,omitempty"`
}

// UpdateFirewallRuleRequest represents the request to update a firewall rule
type UpdateFirewallRuleRequest struct {
	Name          string                 `json:"name,omitempty"`
	FilterExpr    string                 `json:"filter_expr,omitempty"`
	Action        string                 `json:"action,omitempty"`
	ActionDetails map[string]interface{} `json:"action_details,omitempty"`
	IsEnabled     *bool                  `json:"is_enabled,omitempty"`
	Priority      int                    `json:"priority,omitempty"`
	Note          string                 `json:"note,omitempty"`
}

// WAFPackage represents a WAF package
type WAFPackage struct {
	ID               string                 `json:"id,omitempty"`
	Name             string                 `json:"name"`
	IsEnabled        bool                   `json:"is_enabled"`
	Provider         string                 `json:"provider,omitempty"`
	DisabledRules    []string               `json:"disabled_rules,omitempty"`
	DisabledRulesets []string               `json:"disabled_rulesets,omitempty"`
	Params           map[string]interface{} `json:"params,omitempty"`
	ParamsSchema     map[string]interface{} `json:"params_schema,omitempty"`
}

// CreateWAFPackageRequest represents the request to create a WAF package
type CreateWAFPackageRequest struct {
	ID string `json:"id"`
}

// UpdateWAFPackageRequest represents the request to update a WAF package
type UpdateWAFPackageRequest struct {
	IsEnabled        *bool                  `json:"is_enabled,omitempty"`
	DisabledRules    []string               `json:"disabled_rules,omitempty"`
	DisabledRulesets []string               `json:"disabled_rulesets,omitempty"`
	Params           map[string]interface{} `json:"params,omitempty"`
}

// WAFRule represents a WAF rule
type WAFRule struct {
	ID        string `json:"id,omitempty"`
	RuleID    string `json:"rule_id"`
	IsEnabled bool   `json:"is_enabled"`
	Action    string `json:"action,omitempty"`
}

// CreateWAFRuleRequest represents the request to create a WAF rule
type CreateWAFRuleRequest struct {
	RuleID    string `json:"rule_id"`
	IsEnabled bool   `json:"is_enabled"`
	Action    string `json:"action,omitempty"`
}

// UpdateWAFRuleRequest represents the request to update a WAF rule
type UpdateWAFRuleRequest struct {
	IsEnabled *bool  `json:"is_enabled,omitempty"`
	Action    string `json:"action,omitempty"`
}

// SSLCertificate represents an SSL certificate
type SSLCertificate struct {
	ID          string    `json:"id,omitempty"`
	DomainNames []string  `json:"domain_names,omitempty"`
	Type        string    `json:"type,omitempty"`
	Issuer      string    `json:"issuer,omitempty"`
	KeyType     string    `json:"key_type,omitempty"`
	Active      bool      `json:"active,omitempty"`
	IsRevoked   bool      `json:"is_revoked,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
	ExpiryDate  time.Time `json:"expiry_date,omitempty"`
}

// CreateSSLCertificateRequest represents the request to issue an SSL certificate
type CreateSSLCertificateRequest struct {
	DomainNames []string `json:"domain_names"`
	KeyType     string   `json:"key_type,omitempty"`
}

// LoadBalancer represents a load balancer
type LoadBalancer struct {
	ID          string                   `json:"id,omitempty"`
	Name        string                   `json:"name"`
	Description string                   `json:"description,omitempty"`
	Enabled     bool                     `json:"enabled"`
	Origins     []LoadBalancerOrigin     `json:"origins"`
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	Region      string                   `json:"region,omitempty"`
}

// LoadBalancerOrigin represents an origin server in a load balancer
type LoadBalancerOrigin struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Weight  int    `json:"weight,omitempty"`
	Enabled bool   `json:"enabled"`
}

// LoadBalancerHealthCheck represents health check configuration
type LoadBalancerHealthCheck struct {
	Enabled  bool   `json:"enabled"`
	Path     string `json:"path,omitempty"`
	Interval int    `json:"interval,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Retries  int    `json:"retries,omitempty"`
}

// CreateLoadBalancerRequest represents the request to create a load balancer
type CreateLoadBalancerRequest struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description,omitempty"`
	Enabled     bool                     `json:"enabled"`
	Origins     []LoadBalancerOrigin     `json:"origins"`
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	Region      string                   `json:"region,omitempty"`
}

// UpdateLoadBalancerRequest represents the request to update a load balancer
type UpdateLoadBalancerRequest struct {
	Name        string                   `json:"name,omitempty"`
	Description string                   `json:"description,omitempty"`
	Enabled     *bool                    `json:"enabled,omitempty"`
	Origins     []LoadBalancerOrigin     `json:"origins,omitempty"`
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	Region      string                   `json:"region,omitempty"`
}
