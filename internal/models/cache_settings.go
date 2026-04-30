// Package models defines data structures for VergeCloud API responses and requests.
package models

import (
	"encoding/json"
	"strconv"
	"strings"
)

// CacheSettings represents cache settings for a domain (GET/PATCH /cdn/v1/caching/{domain}).
// Deprecated API fields (cache_page_200, cache_scheme, cache_ignore_sc) are not modeled.
type CacheSettings struct {
	CacheDeveloperMode    bool   `json:"cache_developer_mode"`
	CacheConsistentUptime bool   `json:"cache_consistent_uptime"`
	CacheMaxSize          int64  `json:"cache_max_size"`
	CacheStatus           string `json:"cache_status"`
	CacheMaxAge           string `json:"cache_max_age"`
	CachePageAny          string `json:"cache_page_any"`
	CacheBrowser          string `json:"cache_browser"`
	CacheBypassOnCookie   bool   `json:"cache_bypass_on_cookie"`
	CacheCookie           string `json:"cache_cookie"`
	CacheArgs             bool   `json:"cache_args"`
	CacheArg              string `json:"cache_arg"`
}

// UnmarshalJSON supports cache_max_size as a JSON number or string (including values with trailing commas).
func (c *CacheSettings) UnmarshalJSON(data []byte) error {
	type wire struct {
		CacheDeveloperMode    bool            `json:"cache_developer_mode"`
		CacheConsistentUptime bool            `json:"cache_consistent_uptime"`
		CacheMaxSize          json.RawMessage `json:"cache_max_size"`
		CacheStatus           string          `json:"cache_status"`
		CacheMaxAge           string          `json:"cache_max_age"`
		CachePageAny          string          `json:"cache_page_any"`
		CacheBrowser          string          `json:"cache_browser"`
		CacheBypassOnCookie   bool            `json:"cache_bypass_on_cookie"`
		CacheCookie           string          `json:"cache_cookie"`
		CacheArgs             bool            `json:"cache_args"`
		CacheArg              string          `json:"cache_arg"`
	}

	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}

	c.CacheDeveloperMode = w.CacheDeveloperMode
	c.CacheConsistentUptime = w.CacheConsistentUptime
	c.CacheMaxSize = parseFlexibleInt64JSON(w.CacheMaxSize)
	c.CacheStatus = w.CacheStatus
	c.CacheMaxAge = w.CacheMaxAge
	c.CachePageAny = w.CachePageAny
	c.CacheBrowser = w.CacheBrowser
	c.CacheBypassOnCookie = w.CacheBypassOnCookie
	c.CacheCookie = w.CacheCookie
	c.CacheArgs = w.CacheArgs
	c.CacheArg = w.CacheArg

	return nil
}

func parseFlexibleInt64JSON(raw json.RawMessage) int64 {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}

	var n int64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n
	}

	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return int64(f)
	}

	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0
	}

	s = strings.TrimSuffix(strings.TrimSpace(s), ",")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}

	return v
}
