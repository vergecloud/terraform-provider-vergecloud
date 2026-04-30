package models

// PageRule is a CDN page rule (GET/POST response body for /cdn/v1/page-rules/...).
type PageRule struct {
	ID                              string               `json:"id,omitempty"`
	DomainID                        string               `json:"domain_id,omitempty"`
	Seq                             int                  `json:"seq,omitempty"`
	URL                             string               `json:"url"`
	CacheMaxAge                     string               `json:"cache_max_age,omitempty"`
	CacheAny                        string               `json:"cache_any,omitempty"`
	CacheCookie                     string               `json:"cache_cookie,omitempty"`
	CacheDeviceType                 bool                 `json:"cache_device_type,omitempty"`
	CacheArgs                       bool                 `json:"cache_args,omitempty"`
	CacheArg                        string               `json:"cache_arg,omitempty"`
	CacheBrowser                    string               `json:"cache_browser,omitempty"`
	CacheBypassOnCookie             bool                 `json:"cache_bypass_on_cookie,omitempty"`
	CacheIgnoreVary                 bool                 `json:"cache_ignore_vary,omitempty"`
	OriginCacheControl              bool                 `json:"origin_cache_control,omitempty"`
	CorsHeader                      string               `json:"cors_header,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	SlinkSecret                     string               `json:"slink_secret,omitempty"`
	SlinkMD5                        []string             `json:"slink_md5,omitempty"`
	LoadBalancer                    *string              `json:"load_balancer,omitempty"`
	EdgeComputeID                   *string              `json:"edge_compute_id,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	ReqCustomHeaders                []map[string]any     `json:"req_custom_headers,omitempty"`
	ResCustomHeaders                []map[string]any     `json:"res_custom_headers,omitempty"`
	ReqHideHeaders                  []string             `json:"req_hide_headers,omitempty"`
	ResHideHeaders                  []string             `json:"res_hide_headers,omitempty"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	Redirect                        *PageRuleRedirect    `json:"redirect,omitempty"`
	CacheLevel                      string               `json:"cache_level,omitempty"`
	WAFStatus                       bool                 `json:"waf_status,omitempty"`
	Acceleration                    *Acceleration        `json:"acceleration,omitempty"`
	SlinkStatus                     bool                 `json:"slink_status,omitempty"`
	Status                          bool                 `json:"status"`
}

// Acceleration configures edge acceleration for a page rule.
type Acceleration struct {
	Status     string   `json:"status,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
}

// PageRuleRedirect is the redirect block on a page rule.
type PageRuleRedirect struct {
	Enable     bool   `json:"enable"`
	StatusCode int    `json:"status_code,omitempty"`
	URL        string `json:"url,omitempty"`
}

// UpstreamTimeout is connect/read/send timeouts in seconds (set_upstream_timeout).
type UpstreamTimeout struct {
	ConnectTimeout int `json:"connect_timeout,omitempty"`
	ReadTimeout    int `json:"read_timeout,omitempty"`
	SendTimeout    int `json:"send_timeout,omitempty"`
}

// PageRuleImageResize matches the page-rule image_resize object.
type PageRuleImageResize struct {
	Status    string `json:"status,omitempty"`
	HeightBy  string `json:"height_by,omitempty"`
	WidthBy   string `json:"width_by,omitempty"`
	Mode      string `json:"mode,omitempty"`
	ModeBy    string `json:"mode_by,omitempty"`
	QualityBy string `json:"quality_by,omitempty"`
}

// CreatePageRuleRequest is the JSON body for POST /cdn/v1/page-rules/{domain}.
type CreatePageRuleRequest struct {
	CacheMaxAge                     string               `json:"cache_max_age,omitempty"`
	CacheAny                        string               `json:"cache_any,omitempty"`
	CacheCookie                     string               `json:"cache_cookie,omitempty"`
	CacheDeviceType                 bool                 `json:"cache_device_type,omitempty"`
	CacheArgs                       bool                 `json:"cache_args,omitempty"`
	CacheArg                        string               `json:"cache_arg,omitempty"`
	CacheBrowser                    string               `json:"cache_browser,omitempty"`
	CacheBypassOnCookie             bool                 `json:"cache_bypass_on_cookie,omitempty"`
	CacheIgnoreVary                 bool                 `json:"cache_ignore_vary,omitempty"`
	OriginCacheControl              bool                 `json:"origin_cache_control,omitempty"`
	CorsHeader                      string               `json:"cors_header,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	SlinkSecret                     string               `json:"slink_secret,omitempty"`
	SlinkMD5                        []string             `json:"slink_md5,omitempty"`
	LoadBalancer                    *string              `json:"load_balancer,omitempty"`
	EdgeComputeID                   *string              `json:"edge_compute_id,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	ReqCustomHeaders                []map[string]any     `json:"req_custom_headers,omitempty"`
	ResCustomHeaders                []map[string]any     `json:"res_custom_headers,omitempty"`
	ReqHideHeaders                  []string             `json:"req_hide_headers,omitempty"`
	ResHideHeaders                  []string             `json:"res_hide_headers,omitempty"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	Redirect                        *PageRuleRedirect    `json:"redirect,omitempty"`
	DomainID                        string               `json:"domain_id,omitempty"`
	Seq                             int                  `json:"seq,omitempty"`
	URL                             string               `json:"url"`
	CacheLevel                      string               `json:"cache_level,omitempty"`
	WAFStatus                       bool                 `json:"waf_status,omitempty"`
	Acceleration                    *Acceleration        `json:"acceleration,omitempty"`
	SlinkStatus                     bool                 `json:"slink_status,omitempty"`
	Status                          bool                 `json:"status"`
}

// UpdatePageRuleRequest is the JSON body for PUT/PATCH on a single page rule.
type UpdatePageRuleRequest struct {
	URL                             string               `json:"url,omitempty"`
	Status                          *bool                `json:"status,omitempty"`
	CacheLevel                      string               `json:"cache_level,omitempty"`
	CacheMaxAge                     string               `json:"cache_max_age,omitempty"`
	CacheAny                        string               `json:"cache_any,omitempty"`
	CacheCookie                     string               `json:"cache_cookie,omitempty"`
	CacheDeviceType                 *bool                `json:"cache_device_type,omitempty"`
	CacheArgs                       *bool                `json:"cache_args,omitempty"`
	CacheArg                        string               `json:"cache_arg,omitempty"`
	CacheBrowser                    string               `json:"cache_browser,omitempty"`
	CacheBypassOnCookie             *bool                `json:"cache_bypass_on_cookie,omitempty"`
	CacheIgnoreVary                 *bool                `json:"cache_ignore_vary,omitempty"`
	OriginCacheControl              *bool                `json:"origin_cache_control,omitempty"`
	WAFStatus                       *bool                `json:"waf_status,omitempty"`
	Acceleration                    *Acceleration        `json:"acceleration,omitempty"`
	Redirect                        *PageRuleRedirect    `json:"redirect,omitempty"`
	ReqCustomHeaders                []map[string]any     `json:"req_custom_headers,omitempty"`
	ReqHideHeaders                  []string             `json:"req_hide_headers,omitempty"`
	ResCustomHeaders                []map[string]any     `json:"res_custom_headers,omitempty"`
	ResHideHeaders                  []string             `json:"res_hide_headers,omitempty"`
	CorsHeader                      string               `json:"cors_header,omitempty"`
	RewriteURL                      string               `json:"rewrite_url,omitempty"`
	LoadBalancer                    *string              `json:"load_balancer,omitempty"`
	EdgeComputeID                   *string              `json:"edge_compute_id,omitempty"`
	ChangeHostHeaderForCnameRecords string               `json:"change_host_header_for_cname_records,omitempty"`
	SetUpstreamTimeout              *UpstreamTimeout     `json:"set_upstream_timeout,omitempty"`
	ImageResize                     *PageRuleImageResize `json:"image_resize,omitempty"`
	SlinkStatus                     *bool                `json:"slink_status,omitempty"`
	SlinkSecret                     string               `json:"slink_secret,omitempty"`
	SlinkMD5                        []string             `json:"slink_md5,omitempty"`
}
