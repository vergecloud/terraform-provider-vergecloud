package models

import "time"

// PageRule represents a page rule.
type PageRule struct {
	CreatedAt                       time.Time            `json:"created_at,omitempty"`
	UpdatedAt                       time.Time            `json:"updated_at,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	Redirect                        *PageRuleRedirect    `json:"redirect,omitempty"`
	Acceleration                    *Acceleration        `json:"acceleration,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	LoadBalancer                    string               `json:"load_balancer,omitempty"`
	CacheLevel                      string               `json:"cache_level,omitempty"`
	CacheMaxAge                     string               `json:"cache_max_age,omitempty"`
	CacheBrowser                    string               `json:"cache_browser,omitempty"`
	CacheAny                        string               `json:"cache_any,omitempty"`
	CacheArg                        string               `json:"cache_arg,omitempty"`
	SlinkSecret                     string               `json:"slink_secret,omitempty"`
	CacheCookie                     string               `json:"cache_cookie,omitempty"`
	URL                             string               `json:"url"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	EdgeComputeID                   string               `json:"edge_compute_id,omitempty"`
	DomainID                        string               `json:"domain_id,omitempty"`
	ID                              string               `json:"id,omitempty"`
	CorsHeader                      string               `json:"cors_header,omitempty"`
	ReqCustomHeaders                []map[string]any     `json:"req_custom_headers,omitempty"`
	ReqHideHeaders                  []string             `json:"req_hide_headers,omitempty"`
	ResCustomHeaders                []map[string]any     `json:"res_custom_headers,omitempty"`
	ResHideHeaders                  []string             `json:"res_hide_headers,omitempty"`
	SlinkMD5                        []string             `json:"slink_md5,omitempty"`
	Seq                             int                  `json:"seq,omitempty"`
	WAFStatus                       bool                 `json:"waf_status,omitempty"`
	OriginCacheControl              bool                 `json:"origin_cache_control,omitempty"`
	CacheIgnoreVary                 bool                 `json:"cache_ignore_vary,omitempty"`
	CacheByDeviceType               bool                 `json:"cache_by_device_type,omitempty"`
	Status                          bool                 `json:"status"`
	CacheBypassOnCookie             bool                 `json:"cache_bypass_on_cookie,omitempty"`
	SlinkStatus                     bool                 `json:"slink_status,omitempty"`
	CacheArgs                       bool                 `json:"cache_args,omitempty"`
	IsProtected                     bool                 `json:"is_protected,omitempty"`
}

// Acceleration represents acceleration settings.
type Acceleration struct {
	Status     string   `json:"status,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
}

// PageRuleRedirect represents redirect settings.
type PageRuleRedirect struct {
	URL        string `json:"url,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
}

// UpstreamTimeout represents upstream timeout settings.
type UpstreamTimeout struct {
	Connect int `json:"connect,omitempty"`
	Send    int `json:"send,omitempty"`
	Read    int `json:"read,omitempty"`
}

// PageRuleImageResize represents image resize settings.
type PageRuleImageResize struct {
	Format  string `json:"format,omitempty"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Quality int    `json:"quality,omitempty"`
	Enabled bool   `json:"enabled,omitempty"`
}

// CreatePageRuleRequest represents the request to create a page rule.
type CreatePageRuleRequest struct {
	Acceleration                    *Acceleration        `json:"acceleration,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	Redirect                        *PageRuleRedirect    `json:"redirect,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	CacheAny                        string               `json:"cache_any,omitempty"`
	CacheArg                        string               `json:"cache_arg,omitempty"`
	SlinkSecret                     string               `json:"slink_secret,omitempty"`
	CacheCookie                     string               `json:"cache_cookie,omitempty"`
	CacheLevel                      string               `json:"cache_level,omitempty"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	EdgeComputeID                   string               `json:"edge_compute_id,omitempty"`
	LoadBalancer                    string               `json:"load_balancer,omitempty"`
	URL                             string               `json:"url"`
	CacheBrowser                    string               `json:"cache_browser,omitempty"`
	CacheMaxAge                     string               `json:"cache_max_age,omitempty"`
	CorsHeader                      string               `json:"cors_header,omitempty"`
	ReqHideHeaders                  []string             `json:"req_hide_headers,omitempty"`
	ResCustomHeaders                []map[string]any     `json:"res_custom_headers,omitempty"`
	ResHideHeaders                  []string             `json:"res_hide_headers,omitempty"`
	ReqCustomHeaders                []map[string]any     `json:"req_custom_headers,omitempty"`
	SlinkMD5                        []string             `json:"slink_md5,omitempty"`
	WAFStatus                       bool                 `json:"waf_status,omitempty"`
	OriginCacheControl              bool                 `json:"origin_cache_control,omitempty"`
	CacheIgnoreVary                 bool                 `json:"cache_ignore_vary,omitempty"`
	CacheByDeviceType               bool                 `json:"cache_by_device_type,omitempty"`
	CacheBypassOnCookie             bool                 `json:"cache_bypass_on_cookie,omitempty"`
	Status                          bool                 `json:"status"`
	SlinkStatus                     bool                 `json:"slink_status,omitempty"`
	CacheArgs                       bool                 `json:"cache_args,omitempty"`
}

// UpdatePageRuleRequest represents the request to update a page rule.
type UpdatePageRuleRequest struct {
	URL    string `json:"url,omitempty"`
	Status *bool  `json:"status,omitempty"`

	// Cache settings
	CacheLevel          string `json:"cache_level,omitempty"`
	CacheMaxAge         string `json:"cache_max_age,omitempty"`
	CacheBrowser        string `json:"cache_browser,omitempty"`
	CacheAny            string `json:"cache_any,omitempty"`
	CacheArg            string `json:"cache_arg,omitempty"`
	CacheArgs           *bool  `json:"cache_args,omitempty"`
	CacheCookie         string `json:"cache_cookie,omitempty"`
	CacheBypassOnCookie *bool  `json:"cache_bypass_on_cookie,omitempty"`
	CacheByDeviceType   *bool  `json:"cache_by_device_type,omitempty"`
	CacheIgnoreVary     *bool  `json:"cache_ignore_vary,omitempty"`
	OriginCacheControl  *bool  `json:"origin_cache_control,omitempty"`

	// Security settings
	WAFStatus *bool `json:"waf_status,omitempty"`

	// Performance settings
	Acceleration *Acceleration `json:"acceleration,omitempty"`

	// Redirect settings
	Redirect *PageRuleRedirect `json:"redirect,omitempty"`

	// Headers
	ReqCustomHeaders []map[string]any `json:"req_custom_headers,omitempty"`
	ReqHideHeaders   []string         `json:"req_hide_headers,omitempty"`
	ResCustomHeaders []map[string]any `json:"res_custom_headers,omitempty"`
	ResHideHeaders   []string         `json:"res_hide_headers,omitempty"`

	// Other settings
	CorsHeader                      string               `json:"cors_header,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	LoadBalancer                    string               `json:"load_balancer,omitempty"`
	EdgeComputeID                   string               `json:"edge_compute_id,omitempty"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`

	// Secure link settings
	SlinkStatus *bool    `json:"slink_status,omitempty"`
	SlinkSecret string   `json:"slink_secret,omitempty"`
	SlinkMD5    []string `json:"slink_md5,omitempty"`
}
