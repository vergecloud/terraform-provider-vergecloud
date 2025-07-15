package models

// RateLimitRule represents a rate limit rule.
type RateLimitRule struct {
	ActionDetails  *ChallengeAction `json:"action_details,omitempty"`
	ID             string           `json:"id,omitempty"`
	URLPattern     string           `json:"url_pattern"`
	Action         string           `json:"action,omitempty"`
	Description    string           `json:"description,omitempty"`
	AllowedMethods []string         `json:"allowed_methods,omitempty"`
	ExcludeSources []string         `json:"exclude_sources,omitempty"`
	Rate           int              `json:"rate"`
	TimeDuration   int              `json:"time_duration"`
	Burst          int              `json:"burst,omitempty"`
	BlockDuration  int              `json:"block_duration,omitempty"`
	IsEnabled      bool             `json:"is_enabled"`
}

// ChallengeAction represents challenge action details.
type ChallengeAction struct {
	Mode      int  `json:"mode,omitempty"`
	TTL       int  `json:"ttl,omitempty"`
	HTTPSOnly bool `json:"https_only,omitempty"`
}

// CreateRateLimitRuleRequest represents the request to create a rate limit rule.
type CreateRateLimitRuleRequest struct {
	ActionDetails  *ChallengeAction `json:"action_details,omitempty"`
	URLPattern     string           `json:"url_pattern"`
	Action         string           `json:"action,omitempty"`
	Description    string           `json:"description,omitempty"`
	AllowedMethods []string         `json:"allowed_methods,omitempty"`
	ExcludeSources []string         `json:"exclude_sources,omitempty"`
	Rate           int              `json:"rate"`
	TimeDuration   int              `json:"time_duration"`
	Burst          int              `json:"burst,omitempty"`
	BlockDuration  int              `json:"block_duration,omitempty"`
	IsEnabled      bool             `json:"is_enabled"`
}

// UpdateRateLimitRuleRequest represents the request to update a rate limit rule.
type UpdateRateLimitRuleRequest struct {
	ActionDetails  *ChallengeAction `json:"action_details,omitempty"`
	IsEnabled      *bool            `json:"is_enabled,omitempty"`
	URLPattern     string           `json:"url_pattern,omitempty"`
	Action         string           `json:"action,omitempty"`
	Description    string           `json:"description,omitempty"`
	AllowedMethods []string         `json:"allowed_methods,omitempty"`
	ExcludeSources []string         `json:"exclude_sources,omitempty"`
	Rate           int              `json:"rate,omitempty"`
	TimeDuration   int              `json:"time_duration,omitempty"`
	Burst          int              `json:"burst,omitempty"`
	BlockDuration  int              `json:"block_duration,omitempty"`
}

// HealthCheck represents a health check.
type HealthCheck struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Address     string `json:"address"`
	Path        string `json:"path,omitempty"`
	Description string `json:"description,omitempty"`
	Zone        string `json:"zone,omitempty"`
	Port        int    `json:"port,omitempty"`
	Interval    int    `json:"interval,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	Retries     int    `json:"retries,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// CreateHealthCheckRequest represents the request to create a health check.
type CreateHealthCheckRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Address     string `json:"address"`
	Path        string `json:"path,omitempty"`
	Description string `json:"description,omitempty"`
	Zone        string `json:"zone,omitempty"`
	Port        int    `json:"port,omitempty"`
	Interval    int    `json:"interval,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	Retries     int    `json:"retries,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// UpdateHealthCheckRequest represents the request to update a health check.
type UpdateHealthCheckRequest struct {
	Enabled     *bool  `json:"enabled,omitempty"`
	Name        string `json:"name,omitempty"`
	Type        string `json:"type,omitempty"`
	Address     string `json:"address,omitempty"`
	Path        string `json:"path,omitempty"`
	Description string `json:"description,omitempty"`
	Zone        string `json:"zone,omitempty"`
	Port        int    `json:"port,omitempty"`
	Interval    int    `json:"interval,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	Retries     int    `json:"retries,omitempty"`
}

// LogForwarder represents a log forwarder.
type LogForwarder struct {
	Config      map[string]any `json:"config,omitempty"`
	ID          string         `json:"id,omitempty"`
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Destination string         `json:"destination"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
}

// CreateLogForwarderRequest represents the request to create a log forwarder.
type CreateLogForwarderRequest struct {
	Config      map[string]any `json:"config,omitempty"`
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Destination string         `json:"destination"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
}

// UpdateLogForwarderRequest represents the request to update a log forwarder.
type UpdateLogForwarderRequest struct {
	Name        string         `json:"name,omitempty"`
	Type        string         `json:"type,omitempty"`
	Enabled     *bool          `json:"enabled,omitempty"`
	Destination string         `json:"destination,omitempty"`
	Config      map[string]any `json:"config,omitempty"`
	Description string         `json:"description,omitempty"`
}

// Country represents a country for geo-filtering.
type Country struct {
	Name         string   `json:"name"`
	Alpha2Code   string   `json:"alpha2_code"`
	Flag         string   `json:"flag"`
	CallingCodes []string `json:"calling_codes"`
}

// DdosSettings represents DDoS protection settings.
type DdosSettings struct {
	IsEnabled      bool           `json:"is_enabled"`
	ProtectionMode string         `json:"protection_mode"`
	HTTPSOnly      bool           `json:"https_only"`
	TTL            int            `json:"ttl"`
	CaptchaService string         `json:"captcha_service"`
	SiteKey        string         `json:"site_key"`
	SecretKey      string         `json:"secret_key"`
	Preflight      *DdosPreflight `json:"preflight,omitempty"`
}

// DdosPreflight represents CORS preflight settings for DDoS protection.
type DdosPreflight struct {
	AccessOrigin        string   `json:"access_origin"`
	AccessMethods       []string `json:"access_methods"`
	AccessHeaders       string   `json:"access_headers"`
	AccessExposeHeaders string   `json:"access_expose_headers"`
	AccessCredentials   string   `json:"access_credentials"`
}

// DdosRule represents a DDoS protection rule.
type DdosRule struct {
	ID          string   `json:"id"`
	URLPattern  string   `json:"url_pattern"`
	Action      string   `json:"action"`
	Description string   `json:"description"`
	IsEnabled   bool     `json:"is_enabled"`
	Sources     []string `json:"sources"`
}

// CustomPages represents custom error pages configuration.
type CustomPages struct {
	DdosCaptcha       *CustomPage `json:"ddos_captcha,omitempty"`
	DdosJS            *CustomPage `json:"ddos_js,omitempty"`
	Error500          *CustomPage `json:"error_500,omitempty"`
	FirewallError     *CustomPage `json:"firewall_error,omitempty"`
	RateLimitExceeded *CustomPage `json:"rate_limit_exceeded,omitempty"`
	SecureLinkExpired *CustomPage `json:"secure_link_expired,omitempty"`
	SecureLinkInvalid *CustomPage `json:"secure_link_invalid,omitempty"`
	UnderConstruction *CustomPage `json:"under_construction,omitempty"`
	WafProtection     *CustomPage `json:"waf_protection,omitempty"`
}

// CustomPage represents a single custom error page.
type CustomPage struct {
	Type       string `json:"type"`
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
}

// OrganizationMember represents an organization member.
type OrganizationMember struct {
	ID        string   `json:"id"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	Scope     string   `json:"scope"`
	Domains   []string `json:"domains"`
	Status    string   `json:"status"`
	InvitedAt string   `json:"invited_at"`
	JoinedAt  string   `json:"joined_at"`
}

// Feature represents a domain feature.
type Feature struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// AccelerationSettings represents acceleration settings.
type AccelerationSettings struct {
	Status     string   `json:"status,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
}

// HealthCheckZone represents a health check zone.
type HealthCheckZone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LoadBalancerRegion represents a load balancer region.
type LoadBalancerRegion struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

// WAFPackageDetails represents detailed WAF package information.
type WAFPackageDetails struct {
	Params           map[string]any `json:"params,omitempty"`
	ParamsSchema     map[string]any `json:"params_schema,omitempty"`
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	PackageVendor    string         `json:"package_vendor,omitempty"`
	DisabledRules    []string       `json:"disabled_rules,omitempty"`
	DisabledRulesets []string       `json:"disabled_rulesets,omitempty"`
	Rulesets         []WAFRuleset   `json:"rulesets,omitempty"`
	IsEnabled        bool           `json:"is_enabled"`
}

// WAFRuleset represents a WAF ruleset.
type WAFRuleset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Rules       []WAFRule `json:"rules,omitempty"`
}
