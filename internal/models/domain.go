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

// CreateDomainRequest represents the request to create a domain.
type CreateDomainRequest struct {
	Domain     string `json:"domain"`
	DomainType string `json:"domain_type"`
	// PlanLevel is sent when non-nil (use a pointer so 0 is encoded; omitempty only drops nil).
	PlanLevel *int `json:"plan_level,omitempty"`
}

// DNSRecord represents a DNS record.
type DNSRecord struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// CreateDNSRecordRequest represents the request to create a DNS record.
type CreateDNSRecordRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// UpdateDNSRecordRequest represents the request to update a DNS record.
type UpdateDNSRecordRequest struct {
	Name     string `json:"name,omitempty"`
	Type     string `json:"type,omitempty"`
	Content  string `json:"content,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Proxied  bool   `json:"proxied,omitempty"`
}

// FirewallRule represents a firewall rule.
type FirewallRule struct {
	ActionDetails map[string]any `json:"action_details,omitempty"`
	ID            string         `json:"id,omitempty"`
	Name          string         `json:"name"`
	FilterExpr    string         `json:"filter_expr"`
	Action        string         `json:"action"`
	Note          string         `json:"note,omitempty"`
	Priority      int            `json:"priority,omitempty"`
	IsEnabled     bool           `json:"is_enabled"`
}

// CreateFirewallRuleRequest represents the request to create a firewall rule.
type CreateFirewallRuleRequest struct {
	ActionDetails map[string]any `json:"action_details,omitempty"`
	Name          string         `json:"name"`
	FilterExpr    string         `json:"filter_expr"`
	Action        string         `json:"action"`
	Note          string         `json:"note,omitempty"`
	Priority      int            `json:"priority,omitempty"`
	IsEnabled     bool           `json:"is_enabled"`
}

// UpdateFirewallRuleRequest represents the request to update a firewall rule.
type UpdateFirewallRuleRequest struct {
	ActionDetails map[string]any `json:"action_details,omitempty"`
	IsEnabled     *bool          `json:"is_enabled,omitempty"`
	Name          string         `json:"name,omitempty"`
	FilterExpr    string         `json:"filter_expr,omitempty"`
	Action        string         `json:"action,omitempty"`
	Note          string         `json:"note,omitempty"`
	Priority      int            `json:"priority,omitempty"`
}

// WAFPackage represents a WAF package.
type WAFPackage struct {
	Params           map[string]any `json:"params,omitempty"`
	ParamsSchema     map[string]any `json:"params_schema,omitempty"`
	ID               string         `json:"id,omitempty"`
	Name             string         `json:"name"`
	PackageVendor    string         `json:"package_vendor,omitempty"`
	DisabledRules    []string       `json:"disabled_rules,omitempty"`
	DisabledRulesets []string       `json:"disabled_rulesets,omitempty"`
	IsEnabled        bool           `json:"is_enabled"`
}

// CreateWAFPackageRequest represents the request to create a WAF package.
type CreateWAFPackageRequest struct {
	ID string `json:"id"`
}

// UpdateWAFPackageRequest represents the request to update a WAF package.
type UpdateWAFPackageRequest struct {
	IsEnabled        *bool          `json:"is_enabled,omitempty"`
	Params           map[string]any `json:"params,omitempty"`
	DisabledRules    []string       `json:"disabled_rules,omitempty"`
	DisabledRulesets []string       `json:"disabled_rulesets,omitempty"`
}

// WAFRule represents a WAF rule.
type WAFRule struct {
	ID        string `json:"id,omitempty"`
	RuleID    string `json:"rule_id"`
	Action    string `json:"action,omitempty"`
	IsEnabled bool   `json:"is_enabled"`
}

// CreateWAFRuleRequest represents the request to create a WAF rule.
type CreateWAFRuleRequest struct {
	RuleID    string `json:"rule_id"`
	Action    string `json:"action,omitempty"`
	IsEnabled bool   `json:"is_enabled"`
}

// UpdateWAFRuleRequest represents the request to update a WAF rule.
type UpdateWAFRuleRequest struct {
	IsEnabled *bool  `json:"is_enabled,omitempty"`
	Action    string `json:"action,omitempty"`
}

// SSLCertificate represents an SSL certificate.
type SSLCertificate struct {
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
	ExpiryDate  time.Time `json:"expiry_date,omitempty"`
	ID          string    `json:"id,omitempty"`
	Type        string    `json:"type,omitempty"`
	Issuer      string    `json:"issuer,omitempty"`
	KeyType     string    `json:"key_type,omitempty"`
	DomainNames []string  `json:"domain_names,omitempty"`
	Active      bool      `json:"active,omitempty"`
	IsRevoked   bool      `json:"is_revoked,omitempty"`
}

// CreateSSLCertificateRequest represents the request to issue an SSL certificate.
type CreateSSLCertificateRequest struct {
	KeyType     string   `json:"key_type,omitempty"`
	DomainNames []string `json:"domain_names"`
}

// LoadBalancer represents a load balancer.
type LoadBalancer struct {
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	ID          string                   `json:"id,omitempty"`
	Name        string                   `json:"name"`
	Description string                   `json:"description,omitempty"`
	Region      string                   `json:"region,omitempty"`
	Origins     []LoadBalancerOrigin     `json:"origins"`
	Enabled     bool                     `json:"enabled"`
}

// LoadBalancerOrigin represents an origin server in a load balancer.
type LoadBalancerOrigin struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Weight  int    `json:"weight,omitempty"`
	Enabled bool   `json:"enabled"`
}

// FirewallSettings represents firewall settings for a domain.
type FirewallSettings struct {
	SecurityLevel         string `json:"security_level"`
	ChallengePassage      int    `json:"challenge_passage"`
	BrowserIntegrityCheck bool   `json:"browser_integrity_check"`
	HotlinkProtection     bool   `json:"hotlink_protection"`
	EmailObfuscation      bool   `json:"email_obfuscation"`
	ServerSideExcludes    bool   `json:"server_side_excludes"`
}

// WAFSettings represents WAF settings for a domain.
type WAFSettings struct {
	Mode      string `json:"mode"`
	IsEnabled bool   `json:"is_enabled"`
}

// RateLimitSettings represents rate limit settings for a domain.
type RateLimitSettings struct {
	IsEnabled bool `json:"is_enabled"`
}

// SSLSettings represents SSL settings for a domain.
type SSLSettings struct {
	Mode                  string `json:"mode"`
	MinTLSVersion         string `json:"min_tls_version"`
	CipherSuite           string `json:"cipher_suite"`
	HSTSMaxAge            int    `json:"hsts_max_age"`
	HSTS                  bool   `json:"hsts"`
	HSTSIncludeSubdomains bool   `json:"hsts_include_subdomains"`
	HSTSPreload           bool   `json:"hsts_preload"`
}

// CacheSettings represents cache settings for a domain.
type CacheSettings struct {
	CacheStatus           string `json:"cache_status"`
	CacheBrowser          string `json:"cache_browser"`
	CacheMaxAge           string `json:"cache_max_age"`
	CachePageAny          string `json:"cache_page_any"`
	CacheArg              string `json:"cache_arg"`
	CacheCookie           string `json:"cache_cookie"`
	CacheMaxSize          int    `json:"cache_max_size"`
	CacheArgs             bool   `json:"cache_args"`
	CacheBypassOnCookie   bool   `json:"cache_bypass_on_cookie"`
	CacheConsistentUptime bool   `json:"cache_consistent_uptime"`
	CacheDeveloperMode    bool   `json:"cache_developer_mode"`
}

// LoadBalancerHealthCheck represents health check configuration.
type LoadBalancerHealthCheck struct {
	Path     string `json:"path,omitempty"`
	Interval int    `json:"interval,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Retries  int    `json:"retries,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// CreateLoadBalancerRequest represents the request to create a load balancer.
type CreateLoadBalancerRequest struct {
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	Name        string                   `json:"name"`
	Description string                   `json:"description,omitempty"`
	Region      string                   `json:"region,omitempty"`
	Origins     []LoadBalancerOrigin     `json:"origins"`
	Enabled     bool                     `json:"enabled"`
}

// UpdateLoadBalancerRequest represents the request to update a load balancer.
type UpdateLoadBalancerRequest struct {
	Enabled     *bool                    `json:"enabled,omitempty"`
	HealthCheck *LoadBalancerHealthCheck `json:"health_check,omitempty"`
	Name        string                   `json:"name,omitempty"`
	Description string                   `json:"description,omitempty"`
	Region      string                   `json:"region,omitempty"`
	Origins     []LoadBalancerOrigin     `json:"origins,omitempty"`
}

// User represents a user in VergeCloud.
type User struct {
	CreatedAt     time.Time      `json:"created_at,omitempty"`
	UpdatedAt     time.Time      `json:"updated_at,omitempty"`
	ID            string         `json:"id,omitempty"`
	Name          string         `json:"name"`
	Email         string         `json:"email"`
	Language      string         `json:"language,omitempty"`
	TimeZone      string         `json:"time_zone,omitempty"`
	Theme         string         `json:"theme,omitempty"`
	Organizations []Organization `json:"organizations,omitempty"`
}

// CreateUserRequest represents the request to create a user.
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Language string `json:"language,omitempty"`
	TimeZone string `json:"time_zone,omitempty"`
	Theme    string `json:"theme,omitempty"`
}

// UpdateUserRequest represents the request to update a user.
type UpdateUserRequest struct {
	Name     string `json:"name,omitempty"`
	Language string `json:"language,omitempty"`
	TimeZone string `json:"time_zone,omitempty"`
	Theme    string `json:"theme,omitempty"`
}

// UserInvitation represents a user invitation.
type UserInvitation struct {
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	ID        string    `json:"id,omitempty"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// CreateUserInvitationRequest represents the request to create a user invitation.
type CreateUserInvitationRequest struct {
	Email               string `json:"email"`
	Role                string `json:"role"`
	SendInvitationEmail bool   `json:"send_invitation_email"`
}

// MFAEnrollment represents MFA enrollment configuration.
type MFAEnrollment struct {
	ID                    string                 `json:"id,omitempty"`
	UserID                string                 `json:"user_id,omitempty"`
	Type                  string                 `json:"type"`
	Enabled               bool                   `json:"enabled"`
	CreatedAt             time.Time              `json:"created_at,omitempty"`
	UpdatedAt             time.Time              `json:"updated_at,omitempty"`
	AuthenticationMethods []AuthenticationMethod `json:"authentication_methods,omitempty"`
}

// AuthenticationMethod represents an authentication method.
type AuthenticationMethod struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// CreateMFAEnrollmentRequest represents the request to create MFA enrollment.
type CreateMFAEnrollmentRequest struct {
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// UpdateMFAEnrollmentRequest represents the request to update MFA enrollment.
type UpdateMFAEnrollmentRequest struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// Organization represents an organization.
type Organization struct {
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Website     string    `json:"website,omitempty"`
	Industry    string    `json:"industry,omitempty"`
	Size        string    `json:"size,omitempty"`
	Country     string    `json:"country,omitempty"`
}

// Subscription represents a billing subscription.
type Subscription struct {
	CreatedAt          time.Time `json:"created_at,omitempty"`
	UpdatedAt          time.Time `json:"updated_at,omitempty"`
	ID                 string    `json:"id,omitempty"`
	PlanID             string    `json:"plan_id"`
	Status             string    `json:"status,omitempty"`
	CurrentPeriodStart time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   time.Time `json:"current_period_end,omitempty"`
	CancelAtPeriodEnd  bool      `json:"cancel_at_period_end,omitempty"`
}

// CreateSubscriptionRequest represents the request to create a subscription.
type CreateSubscriptionRequest struct {
	PlanID string `json:"plan_id"`
}

// UpdateSubscriptionRequest represents the request to update a subscription.
type UpdateSubscriptionRequest struct {
	PlanID            string `json:"plan_id,omitempty"`
	CancelAtPeriodEnd *bool  `json:"cancel_at_period_end,omitempty"`
}

// UsageTracking represents usage tracking data.
type UsageTracking struct {
	Period      string                 `json:"period"`
	Usage       map[string]interface{} `json:"usage"`
	Limits      map[string]interface{} `json:"limits"`
	LastUpdated time.Time              `json:"last_updated,omitempty"`
}
