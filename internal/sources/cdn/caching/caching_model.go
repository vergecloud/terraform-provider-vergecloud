package caching

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CachingModel is the Terraform model for caching.
type CachingModel struct {
	CacheDeveloperMode    types.Bool   `tfsdk:"cache_developer_mode"`
	CacheConsistentUptime types.Bool   `tfsdk:"cache_consistent_uptime"`
	CacheMaxSize          types.Int64  `tfsdk:"cache_max_size"`
	CacheStatus           types.String `tfsdk:"cache_status"`
	CacheMaxAge           types.String `tfsdk:"cache_max_age"`
	CachePageAny          types.String `tfsdk:"cache_page_any"`
	CacheBrowser          types.String `tfsdk:"cache_browser"`
	CacheBypassOnCookie   types.Bool   `tfsdk:"cache_bypass_on_cookie"`
	CacheCookie           types.String `tfsdk:"cache_cookie"`
	CacheArgs             types.Bool   `tfsdk:"cache_args"`
	CacheArg              types.String `tfsdk:"cache_arg"`
	Domain                types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *CachingModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.CacheDeveloperMode.IsNull() && !m.CacheDeveloperMode.IsUnknown() {
		out["cache_developer_mode"] = m.CacheDeveloperMode.ValueBool()
	}
	if !m.CacheConsistentUptime.IsNull() && !m.CacheConsistentUptime.IsUnknown() {
		out["cache_consistent_uptime"] = m.CacheConsistentUptime.ValueBool()
	}
	if !m.CacheMaxSize.IsNull() && !m.CacheMaxSize.IsUnknown() {
		out["cache_max_size"] = m.CacheMaxSize.ValueInt64()
	}
	if !m.CacheStatus.IsNull() && !m.CacheStatus.IsUnknown() {
		out["cache_status"] = m.CacheStatus.ValueString()
	}
	if !m.CacheMaxAge.IsNull() && !m.CacheMaxAge.IsUnknown() {
		out["cache_max_age"] = m.CacheMaxAge.ValueString()
	}
	if !m.CachePageAny.IsNull() && !m.CachePageAny.IsUnknown() {
		out["cache_page_any"] = m.CachePageAny.ValueString()
	}
	if !m.CacheBrowser.IsNull() && !m.CacheBrowser.IsUnknown() {
		out["cache_browser"] = m.CacheBrowser.ValueString()
	}
	if !m.CacheBypassOnCookie.IsNull() && !m.CacheBypassOnCookie.IsUnknown() {
		out["cache_bypass_on_cookie"] = m.CacheBypassOnCookie.ValueBool()
	}
	if !m.CacheCookie.IsNull() && !m.CacheCookie.IsUnknown() {
		out["cache_cookie"] = m.CacheCookie.ValueString()
	}
	if !m.CacheArgs.IsNull() && !m.CacheArgs.IsUnknown() {
		out["cache_args"] = m.CacheArgs.ValueBool()
	}
	if !m.CacheArg.IsNull() && !m.CacheArg.IsUnknown() {
		out["cache_arg"] = m.CacheArg.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *CachingModel) FromMap(c map[string]interface{}) {
	if v, ok := c["cache_developer_mode"].(bool); ok {
		m.CacheDeveloperMode = types.BoolValue(v)
	} else if m.CacheDeveloperMode.IsUnknown() {
		m.CacheDeveloperMode = types.BoolNull()
	}
	if v, ok := c["cache_consistent_uptime"].(bool); ok {
		m.CacheConsistentUptime = types.BoolValue(v)
	} else if m.CacheConsistentUptime.IsUnknown() {
		m.CacheConsistentUptime = types.BoolNull()
	}
	if v, ok := client.Int64(c["cache_max_size"]); ok {
		m.CacheMaxSize = types.Int64Value(v)
	} else if m.CacheMaxSize.IsUnknown() {
		m.CacheMaxSize = types.Int64Null()
	}
	if v, ok := c["cache_status"].(string); ok {
		m.CacheStatus = types.StringValue(v)
	} else if m.CacheStatus.IsUnknown() {
		m.CacheStatus = types.StringNull()
	}
	if v, ok := c["cache_max_age"].(string); ok {
		m.CacheMaxAge = types.StringValue(v)
	} else if m.CacheMaxAge.IsUnknown() {
		m.CacheMaxAge = types.StringNull()
	}
	if v, ok := c["cache_page_any"].(string); ok {
		m.CachePageAny = types.StringValue(v)
	} else if m.CachePageAny.IsUnknown() {
		m.CachePageAny = types.StringNull()
	}
	if v, ok := c["cache_browser"].(string); ok {
		m.CacheBrowser = types.StringValue(v)
	} else if m.CacheBrowser.IsUnknown() {
		m.CacheBrowser = types.StringNull()
	}
	if v, ok := c["cache_bypass_on_cookie"].(bool); ok {
		m.CacheBypassOnCookie = types.BoolValue(v)
	} else if m.CacheBypassOnCookie.IsUnknown() {
		m.CacheBypassOnCookie = types.BoolNull()
	}
	if v, ok := c["cache_cookie"].(string); ok {
		m.CacheCookie = types.StringValue(v)
	} else if m.CacheCookie.IsUnknown() {
		m.CacheCookie = types.StringNull()
	}
	if v, ok := c["cache_args"].(bool); ok {
		m.CacheArgs = types.BoolValue(v)
	} else if m.CacheArgs.IsUnknown() {
		m.CacheArgs = types.BoolNull()
	}
	if v, ok := c["cache_arg"].(string); ok {
		m.CacheArg = types.StringValue(v)
	} else if m.CacheArg.IsUnknown() {
		m.CacheArg = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *CachingModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["cache_developer_mode"].(bool); ok {
		m.CacheDeveloperMode = types.BoolValue(v)
	} else if !keepConfigured || m.CacheDeveloperMode.IsUnknown() {
		m.CacheDeveloperMode = types.BoolNull()
	}
	if v, ok := c["cache_consistent_uptime"].(bool); ok {
		m.CacheConsistentUptime = types.BoolValue(v)
	} else if !keepConfigured || m.CacheConsistentUptime.IsUnknown() {
		m.CacheConsistentUptime = types.BoolNull()
	}
	if v, ok := client.Int64(c["cache_max_size"]); ok {
		m.CacheMaxSize = types.Int64Value(v)
	} else if !keepConfigured || m.CacheMaxSize.IsUnknown() {
		m.CacheMaxSize = types.Int64Null()
	}
	if v, ok := c["cache_status"].(string); ok {
		m.CacheStatus = types.StringValue(v)
	} else if !keepConfigured || m.CacheStatus.IsUnknown() {
		m.CacheStatus = types.StringNull()
	}
	if v, ok := c["cache_max_age"].(string); ok {
		m.CacheMaxAge = types.StringValue(v)
	} else if !keepConfigured || m.CacheMaxAge.IsUnknown() {
		m.CacheMaxAge = types.StringNull()
	}
	if v, ok := c["cache_page_any"].(string); ok {
		m.CachePageAny = types.StringValue(v)
	} else if !keepConfigured || m.CachePageAny.IsUnknown() {
		m.CachePageAny = types.StringNull()
	}
	if v, ok := c["cache_browser"].(string); ok {
		m.CacheBrowser = types.StringValue(v)
	} else if !keepConfigured || m.CacheBrowser.IsUnknown() {
		m.CacheBrowser = types.StringNull()
	}
	if v, ok := c["cache_bypass_on_cookie"].(bool); ok {
		m.CacheBypassOnCookie = types.BoolValue(v)
	} else if !keepConfigured || m.CacheBypassOnCookie.IsUnknown() {
		m.CacheBypassOnCookie = types.BoolNull()
	}
	if v, ok := c["cache_cookie"].(string); ok {
		m.CacheCookie = types.StringValue(v)
	} else if !keepConfigured || m.CacheCookie.IsUnknown() {
		m.CacheCookie = types.StringNull()
	}
	if v, ok := c["cache_args"].(bool); ok {
		m.CacheArgs = types.BoolValue(v)
	} else if !keepConfigured || m.CacheArgs.IsUnknown() {
		m.CacheArgs = types.BoolNull()
	}
	if v, ok := c["cache_arg"].(string); ok {
		m.CacheArg = types.StringValue(v)
	} else if !keepConfigured || m.CacheArg.IsUnknown() {
		m.CacheArg = types.StringNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *CachingModel) keepPlanned(planned *CachingModel) {
	m.CacheDeveloperMode = client.KeepKnown(planned.CacheDeveloperMode, m.CacheDeveloperMode).(types.Bool)
	m.CacheConsistentUptime = client.KeepKnown(planned.CacheConsistentUptime, m.CacheConsistentUptime).(types.Bool)
	m.CacheMaxSize = client.KeepKnown(planned.CacheMaxSize, m.CacheMaxSize).(types.Int64)
	m.CacheStatus = client.KeepKnown(planned.CacheStatus, m.CacheStatus).(types.String)
	m.CacheMaxAge = client.KeepKnown(planned.CacheMaxAge, m.CacheMaxAge).(types.String)
	m.CachePageAny = client.KeepKnown(planned.CachePageAny, m.CachePageAny).(types.String)
	m.CacheBrowser = client.KeepKnown(planned.CacheBrowser, m.CacheBrowser).(types.String)
	m.CacheBypassOnCookie = client.KeepKnown(planned.CacheBypassOnCookie, m.CacheBypassOnCookie).(types.Bool)
	m.CacheCookie = client.KeepKnown(planned.CacheCookie, m.CacheCookie).(types.String)
	m.CacheArgs = client.KeepKnown(planned.CacheArgs, m.CacheArgs).(types.Bool)
	m.CacheArg = client.KeepKnown(planned.CacheArg, m.CacheArg).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
