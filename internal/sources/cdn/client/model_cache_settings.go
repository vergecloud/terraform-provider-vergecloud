package client

// CacheSettings - CacheSettings struct
type CacheSettings struct {
	CacheDeveloperMode    bool   `json:"cache_developer_mode,omitempty"`
	CacheConsistentUptime bool   `json:"cache_consistent_uptime,omitempty"`
	CacheMaxSize          int64  `json:"cache_max_size,omitempty"`
	CacheStatus           string `json:"cache_status,omitempty"`
	CacheMaxAge           string `json:"cache_max_age,omitempty"`
	CachePageAny          string `json:"cache_page_any,omitempty"`
	CacheBrowser          string `json:"cache_browser,omitempty"`
	CacheScheme           bool   `json:"cache_scheme,omitempty"`
	CacheBypassOnCookie   bool   `json:"cache_bypass_on_cookie,omitempty"`
	CacheCookie           string `json:"cache_cookie,omitempty"`
	CacheArgs             bool   `json:"cache_args,omitempty"`
	CacheArg              string `json:"cache_arg,omitempty"`
}
