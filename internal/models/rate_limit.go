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

// Feature represents a domain feature.
type Feature struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// FirewallSettings represents firewall settings.
type FirewallSettings struct {
	DefaultActionDetails map[string]any `json:"default_action_details,omitempty"`
	SkipGlobalFirewall   *bool          `json:"skip_global_firewall,omitempty"`
	SkipGlobalWhitelist  *bool          `json:"skip_global_whitelist,omitempty"`
	DefaultAction        string         `json:"default_action,omitempty"`
	IsEnabled            bool           `json:"is_enabled"`
	VerifySNI            bool           `json:"verify_sni,omitempty"`
}

// WAFSettings represents WAF settings.
type WAFSettings struct {
	Mode      string `json:"mode,omitempty"`
	IsEnabled bool   `json:"is_enabled"`
}

// RateLimitSettings represents rate limit settings.
type RateLimitSettings struct {
	IsEnabled bool `json:"is_enabled"`
}

// SSLSettings represents SSL settings.
type SSLSettings struct {
	Mode                  string `json:"mode,omitempty"`
	MinTLSVersion         string `json:"min_tls_version,omitempty"`
	CipherSuite           string `json:"cipher_suite,omitempty"`
	HSTSMaxAge            int    `json:"hsts_max_age,omitempty"`
	HSTS                  bool   `json:"hsts,omitempty"`
	HSTSIncludeSubdomains bool   `json:"hsts_include_subdomains,omitempty"`
	HSTSPreload           bool   `json:"hsts_preload,omitempty"`
}

// CacheSettings represents cache settings.
type CacheSettings struct {
	CacheStatus           string `json:"cache_status,omitempty"`
	CacheBrowser          string `json:"cache_browser,omitempty"`
	CacheMaxAge           string `json:"cache_max_age,omitempty"`
	CachePageAny          string `json:"cache_page_any,omitempty"`
	CacheArg              string `json:"cache_arg,omitempty"`
	CacheCookie           string `json:"cache_cookie,omitempty"`
	CacheMaxSize          int    `json:"cache_max_size,omitempty"`
	CacheArgs             bool   `json:"cache_args,omitempty"`
	CacheBypassOnCookie   bool   `json:"cache_bypass_on_cookie,omitempty"`
	CacheConsistentUptime bool   `json:"cache_consistent_uptime,omitempty"`
	CacheDeveloperMode    bool   `json:"cache_developer_mode,omitempty"`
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
