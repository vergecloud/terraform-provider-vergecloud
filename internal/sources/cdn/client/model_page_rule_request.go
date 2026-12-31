package client

// PageRuleRequest - Settings for creating or updating a page rule. Custom header names can have up to 50 characters, and values up to 1000.
type PageRuleRequest struct {
	Id                              string                                 `json:"id,omitempty"`
	DomainId                        string                                 `json:"domain_id,omitempty"`
	Seq                             int32                                  `json:"seq,omitempty"`
	UrlType                         string                                 `json:"url_type,omitempty"`
	IsProtected                     bool                                   `json:"is_protected,omitempty"`
	Url                             string                                 `json:"url,omitempty"`
	CacheLevel                      string                                 `json:"cache_level,omitempty"`
	WafStatus                       bool                                   `json:"waf_status,omitempty"`
	FwStatus                        bool                                   `json:"fw_status,omitempty"`
	Acceleration                    Acceleration                           `json:"acceleration,omitempty"`
	SlinkStatus                     bool                                   `json:"slink_status,omitempty"`
	Status                          bool                                   `json:"status,omitempty"`
	CreatedAt                       string                                 `json:"created_at,omitempty"`
	UpdatedAt                       string                                 `json:"updated_at,omitempty"`
	CacheMaxAge                     string                                 `json:"cache_max_age,omitempty"`
	CacheAny                        string                                 `json:"cache_any,omitempty"`
	CacheCookie                     string                                 `json:"cache_cookie,omitempty"`
	CacheByDeviceType               bool                                   `json:"cache_by_device_type,omitempty"`
	CacheArgs                       bool                                   `json:"cache_args,omitempty"`
	CacheArg                        string                                 `json:"cache_arg,omitempty"`
	CacheScheme                     bool                                   `json:"cache_scheme,omitempty"`
	CacheBrowser                    string                                 `json:"cache_browser,omitempty"`
	CacheBypassOnCookie             bool                                   `json:"cache_bypass_on_cookie,omitempty"`
	CacheIgnoreVary                 bool                                   `json:"cache_ignore_vary,omitempty"`
	OriginCacheControl              bool                                   `json:"origin_cache_control,omitempty"`
	CorsHeader                      string                                 `json:"cors_header,omitempty"`
	RewriteUrl                      string                                 `json:"rewrite_url,omitempty"`
	SlinkSecret                     string                                 `json:"slink_secret,omitempty"`
	SlinkMd5                        []string                               `json:"slink_md5,omitempty"`
	LoadBalancer                    string                                 `json:"load_balancer,omitempty"`
	EdgeComputeId                   string                                 `json:"edge_compute_id,omitempty"`
	ClusterStatus                   bool                                   `json:"cluster_status,omitempty"`
	ImageResize                     PageRuleImageResize                    `json:"image_resize,omitempty"`
	ClusterId                       string                                 `json:"cluster_id,omitempty"`
	SetUpstreamTimeout              UpstreamTimeout                        `json:"set_upstream_timeout,omitempty"`
	ReqCustomHeaders                []PageRuleRequestAllOfReqCustomHeaders `json:"req_custom_headers,omitempty"`
	ResCustomHeaders                []PageRuleRequestAllOfReqCustomHeaders `json:"res_custom_headers,omitempty"`
	ReqHideHeaders                  []string                               `json:"req_hide_headers,omitempty"`
	ResHideHeaders                  []string                               `json:"res_hide_headers,omitempty"`
	ChangeHostHeaderForCnameRecords string                                 `json:"change_host_header_for_cname_records,omitempty"`
	Redirect                        PageRuleRedirect                       `json:"redirect,omitempty"`
}
