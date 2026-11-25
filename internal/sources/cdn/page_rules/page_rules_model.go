package page_rules

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// PageRulesModel is the Terraform model for page_rules.
type PageRulesModel struct {
	Id                              types.String `tfsdk:"id"`
	DomainId                        types.String `tfsdk:"domain_id"`
	Seq                             types.Int64  `tfsdk:"seq"`
	IsProtected                     types.Bool   `tfsdk:"is_protected"`
	Url                             types.String `tfsdk:"url"`
	CacheLevel                      types.String `tfsdk:"cache_level"`
	WafStatus                       types.Bool   `tfsdk:"waf_status"`
	Acceleration                    types.String `tfsdk:"acceleration"`
	SlinkStatus                     types.Bool   `tfsdk:"slink_status"`
	Status                          types.Bool   `tfsdk:"status"`
	CreatedAt                       types.String `tfsdk:"created_at"`
	UpdatedAt                       types.String `tfsdk:"updated_at"`
	CacheMaxAge                     types.String `tfsdk:"cache_max_age"`
	CacheAny                        types.String `tfsdk:"cache_any"`
	CacheCookie                     types.String `tfsdk:"cache_cookie"`
	CacheByDeviceType               types.Bool   `tfsdk:"cache_by_device_type"`
	CacheArgs                       types.Bool   `tfsdk:"cache_args"`
	CacheArg                        types.String `tfsdk:"cache_arg"`
	CacheBrowser                    types.String `tfsdk:"cache_browser"`
	CacheBypassOnCookie             types.Bool   `tfsdk:"cache_bypass_on_cookie"`
	CacheIgnoreVary                 types.Bool   `tfsdk:"cache_ignore_vary"`
	OriginCacheControl              types.Bool   `tfsdk:"origin_cache_control"`
	CorsHeader                      types.String `tfsdk:"cors_header"`
	RewriteUrl                      types.String `tfsdk:"rewrite_url"`
	SlinkSecret                     types.String `tfsdk:"slink_secret"`
	SlinkMd5                        types.String `tfsdk:"slink_md5"`
	LoadBalancer                    types.String `tfsdk:"load_balancer"`
	EdgeComputeId                   types.String `tfsdk:"edge_compute_id"`
	ImageResize                     types.String `tfsdk:"image_resize"`
	SetUpstreamTimeout              types.String `tfsdk:"set_upstream_timeout"`
	ReqCustomHeaders                types.String `tfsdk:"req_custom_headers"`
	ResCustomHeaders                types.String `tfsdk:"res_custom_headers"`
	ReqHideHeaders                  types.String `tfsdk:"req_hide_headers"`
	ResHideHeaders                  types.String `tfsdk:"res_hide_headers"`
	ChangeHostHeaderForCnameRecords types.String `tfsdk:"change_host_header_for_cname_records"`
	Redirect                        types.String `tfsdk:"redirect"`
	Domain                          types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *PageRulesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.DomainId.IsNull() && !m.DomainId.IsUnknown() {
		out["domain_id"] = m.DomainId.ValueString()
	}
	if !m.Seq.IsNull() && !m.Seq.IsUnknown() {
		out["seq"] = m.Seq.ValueInt64()
	}
	if !m.Url.IsNull() && !m.Url.IsUnknown() {
		out["url"] = m.Url.ValueString()
	}
	if !m.CacheLevel.IsNull() && !m.CacheLevel.IsUnknown() {
		out["cache_level"] = m.CacheLevel.ValueString()
	}
	if !m.WafStatus.IsNull() && !m.WafStatus.IsUnknown() {
		out["waf_status"] = m.WafStatus.ValueBool()
	}
	if !m.Acceleration.IsNull() && !m.Acceleration.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Acceleration.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("acceleration: invalid JSON: %w", err)
		}
		out["acceleration"] = v
	}
	if !m.SlinkStatus.IsNull() && !m.SlinkStatus.IsUnknown() {
		out["slink_status"] = m.SlinkStatus.ValueBool()
	}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueBool()
	}
	if !m.CacheMaxAge.IsNull() && !m.CacheMaxAge.IsUnknown() {
		out["cache_max_age"] = m.CacheMaxAge.ValueString()
	}
	if !m.CacheAny.IsNull() && !m.CacheAny.IsUnknown() {
		out["cache_any"] = m.CacheAny.ValueString()
	}
	if !m.CacheCookie.IsNull() && !m.CacheCookie.IsUnknown() {
		out["cache_cookie"] = m.CacheCookie.ValueString()
	}
	if !m.CacheByDeviceType.IsNull() && !m.CacheByDeviceType.IsUnknown() {
		out["cache_by_device_type"] = m.CacheByDeviceType.ValueBool()
	}
	if !m.CacheArgs.IsNull() && !m.CacheArgs.IsUnknown() {
		out["cache_args"] = m.CacheArgs.ValueBool()
	}
	if !m.CacheArg.IsNull() && !m.CacheArg.IsUnknown() {
		out["cache_arg"] = m.CacheArg.ValueString()
	}
	if !m.CacheBrowser.IsNull() && !m.CacheBrowser.IsUnknown() {
		out["cache_browser"] = m.CacheBrowser.ValueString()
	}
	if !m.CacheBypassOnCookie.IsNull() && !m.CacheBypassOnCookie.IsUnknown() {
		out["cache_bypass_on_cookie"] = m.CacheBypassOnCookie.ValueBool()
	}
	if !m.CacheIgnoreVary.IsNull() && !m.CacheIgnoreVary.IsUnknown() {
		out["cache_ignore_vary"] = m.CacheIgnoreVary.ValueBool()
	}
	if !m.OriginCacheControl.IsNull() && !m.OriginCacheControl.IsUnknown() {
		out["origin_cache_control"] = m.OriginCacheControl.ValueBool()
	}
	if !m.CorsHeader.IsNull() && !m.CorsHeader.IsUnknown() {
		out["cors_header"] = m.CorsHeader.ValueString()
	}
	if !m.RewriteUrl.IsNull() && !m.RewriteUrl.IsUnknown() {
		out["rewrite_url"] = m.RewriteUrl.ValueString()
	}
	if !m.SlinkSecret.IsNull() && !m.SlinkSecret.IsUnknown() {
		out["slink_secret"] = m.SlinkSecret.ValueString()
	}
	if !m.SlinkMd5.IsNull() && !m.SlinkMd5.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.SlinkMd5.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("slink_md5: invalid JSON: %w", err)
		}
		out["slink_md5"] = v
	}
	if !m.LoadBalancer.IsNull() && !m.LoadBalancer.IsUnknown() {
		out["load_balancer"] = m.LoadBalancer.ValueString()
	}
	if !m.EdgeComputeId.IsNull() && !m.EdgeComputeId.IsUnknown() {
		out["edge_compute_id"] = m.EdgeComputeId.ValueString()
	}
	if !m.ImageResize.IsNull() && !m.ImageResize.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ImageResize.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("image_resize: invalid JSON: %w", err)
		}
		out["image_resize"] = v
	}
	if !m.SetUpstreamTimeout.IsNull() && !m.SetUpstreamTimeout.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.SetUpstreamTimeout.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("set_upstream_timeout: invalid JSON: %w", err)
		}
		out["set_upstream_timeout"] = v
	}
	if !m.ReqCustomHeaders.IsNull() && !m.ReqCustomHeaders.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ReqCustomHeaders.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("req_custom_headers: invalid JSON: %w", err)
		}
		out["req_custom_headers"] = v
	}
	if !m.ResCustomHeaders.IsNull() && !m.ResCustomHeaders.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ResCustomHeaders.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("res_custom_headers: invalid JSON: %w", err)
		}
		out["res_custom_headers"] = v
	}
	if !m.ReqHideHeaders.IsNull() && !m.ReqHideHeaders.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ReqHideHeaders.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("req_hide_headers: invalid JSON: %w", err)
		}
		out["req_hide_headers"] = v
	}
	if !m.ResHideHeaders.IsNull() && !m.ResHideHeaders.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ResHideHeaders.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("res_hide_headers: invalid JSON: %w", err)
		}
		out["res_hide_headers"] = v
	}
	if !m.ChangeHostHeaderForCnameRecords.IsNull() && !m.ChangeHostHeaderForCnameRecords.IsUnknown() {
		out["change_host_header_for_cname_records"] = m.ChangeHostHeaderForCnameRecords.ValueString()
	}
	if !m.Redirect.IsNull() && !m.Redirect.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Redirect.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("redirect: invalid JSON: %w", err)
		}
		out["redirect"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *PageRulesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["domain_id"].(string); ok {
		m.DomainId = types.StringValue(v)
	} else if m.DomainId.IsUnknown() {
		m.DomainId = types.StringNull()
	}
	if v, ok := c["seq"].(float64); ok {
		m.Seq = types.Int64Value(int64(v))
	} else if m.Seq.IsUnknown() {
		m.Seq = types.Int64Null()
	}
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else if m.IsProtected.IsUnknown() {
		m.IsProtected = types.BoolNull()
	}
	if v, ok := c["url"].(string); ok {
		m.Url = types.StringValue(v)
	} else if m.Url.IsUnknown() {
		m.Url = types.StringNull()
	}
	if v, ok := c["cache_level"].(string); ok {
		m.CacheLevel = types.StringValue(v)
	} else if m.CacheLevel.IsUnknown() {
		m.CacheLevel = types.StringNull()
	}
	if v, ok := c["waf_status"].(bool); ok {
		m.WafStatus = types.BoolValue(v)
	} else if m.WafStatus.IsUnknown() {
		m.WafStatus = types.BoolNull()
	}
	if v, ok := c["acceleration"]; ok {
		if m.Acceleration.IsNull() || m.Acceleration.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Acceleration = types.StringValue(string(b))
			}
		}
	} else if m.Acceleration.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Acceleration = types.StringNull()
	}
	if v, ok := c["slink_status"].(bool); ok {
		m.SlinkStatus = types.BoolValue(v)
	} else if m.SlinkStatus.IsUnknown() {
		m.SlinkStatus = types.BoolNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else if m.CreatedAt.IsUnknown() {
		m.CreatedAt = types.StringNull()
	}
	if v, ok := c["updated_at"].(string); ok {
		m.UpdatedAt = types.StringValue(v)
	} else if m.UpdatedAt.IsUnknown() {
		m.UpdatedAt = types.StringNull()
	}
	if v, ok := c["cache_max_age"].(string); ok {
		m.CacheMaxAge = types.StringValue(v)
	} else if m.CacheMaxAge.IsUnknown() {
		m.CacheMaxAge = types.StringNull()
	}
	if v, ok := c["cache_any"].(string); ok {
		m.CacheAny = types.StringValue(v)
	} else if m.CacheAny.IsUnknown() {
		m.CacheAny = types.StringNull()
	}
	if v, ok := c["cache_cookie"].(string); ok {
		m.CacheCookie = types.StringValue(v)
	} else if m.CacheCookie.IsUnknown() {
		m.CacheCookie = types.StringNull()
	}
	if v, ok := c["cache_by_device_type"].(bool); ok {
		m.CacheByDeviceType = types.BoolValue(v)
	} else if m.CacheByDeviceType.IsUnknown() {
		m.CacheByDeviceType = types.BoolNull()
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
	if v, ok := c["cache_ignore_vary"].(bool); ok {
		m.CacheIgnoreVary = types.BoolValue(v)
	} else if m.CacheIgnoreVary.IsUnknown() {
		m.CacheIgnoreVary = types.BoolNull()
	}
	if v, ok := c["origin_cache_control"].(bool); ok {
		m.OriginCacheControl = types.BoolValue(v)
	} else if m.OriginCacheControl.IsUnknown() {
		m.OriginCacheControl = types.BoolNull()
	}
	if v, ok := c["cors_header"].(string); ok {
		m.CorsHeader = types.StringValue(v)
	} else if m.CorsHeader.IsUnknown() {
		m.CorsHeader = types.StringNull()
	}
	if v, ok := c["rewrite_url"].(string); ok {
		m.RewriteUrl = types.StringValue(v)
	} else if m.RewriteUrl.IsUnknown() {
		m.RewriteUrl = types.StringNull()
	}
	if v, ok := c["slink_secret"].(string); ok {
		m.SlinkSecret = types.StringValue(v)
	} else if m.SlinkSecret.IsUnknown() {
		m.SlinkSecret = types.StringNull()
	}
	if v, ok := c["slink_md5"]; ok {
		if m.SlinkMd5.IsNull() || m.SlinkMd5.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.SlinkMd5 = types.StringValue(string(b))
			}
		}
	} else if m.SlinkMd5.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.SlinkMd5 = types.StringNull()
	}
	if v, ok := c["load_balancer"].(string); ok {
		m.LoadBalancer = types.StringValue(v)
	} else if m.LoadBalancer.IsUnknown() {
		m.LoadBalancer = types.StringNull()
	}
	if v, ok := c["edge_compute_id"].(string); ok {
		m.EdgeComputeId = types.StringValue(v)
	} else if m.EdgeComputeId.IsUnknown() {
		m.EdgeComputeId = types.StringNull()
	}
	if v, ok := c["image_resize"]; ok {
		if m.ImageResize.IsNull() || m.ImageResize.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ImageResize = types.StringValue(string(b))
			}
		}
	} else if m.ImageResize.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ImageResize = types.StringNull()
	}
	if v, ok := c["set_upstream_timeout"]; ok {
		if m.SetUpstreamTimeout.IsNull() || m.SetUpstreamTimeout.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.SetUpstreamTimeout = types.StringValue(string(b))
			}
		}
	} else if m.SetUpstreamTimeout.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.SetUpstreamTimeout = types.StringNull()
	}
	if v, ok := c["req_custom_headers"]; ok {
		if m.ReqCustomHeaders.IsNull() || m.ReqCustomHeaders.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ReqCustomHeaders = types.StringValue(string(b))
			}
		}
	} else if m.ReqCustomHeaders.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ReqCustomHeaders = types.StringNull()
	}
	if v, ok := c["res_custom_headers"]; ok {
		if m.ResCustomHeaders.IsNull() || m.ResCustomHeaders.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ResCustomHeaders = types.StringValue(string(b))
			}
		}
	} else if m.ResCustomHeaders.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ResCustomHeaders = types.StringNull()
	}
	if v, ok := c["req_hide_headers"]; ok {
		if m.ReqHideHeaders.IsNull() || m.ReqHideHeaders.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ReqHideHeaders = types.StringValue(string(b))
			}
		}
	} else if m.ReqHideHeaders.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ReqHideHeaders = types.StringNull()
	}
	if v, ok := c["res_hide_headers"]; ok {
		if m.ResHideHeaders.IsNull() || m.ResHideHeaders.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ResHideHeaders = types.StringValue(string(b))
			}
		}
	} else if m.ResHideHeaders.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ResHideHeaders = types.StringNull()
	}
	if v, ok := c["change_host_header_for_cname_records"].(string); ok {
		m.ChangeHostHeaderForCnameRecords = types.StringValue(v)
	} else if m.ChangeHostHeaderForCnameRecords.IsUnknown() {
		m.ChangeHostHeaderForCnameRecords = types.StringNull()
	}
	if v, ok := c["redirect"]; ok {
		if m.Redirect.IsNull() || m.Redirect.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Redirect = types.StringValue(string(b))
			}
		}
	} else if m.Redirect.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Redirect = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *PageRulesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["domain_id"].(string); ok {
		m.DomainId = types.StringValue(v)
	} else {
		m.DomainId = types.StringNull()
	}
	if v, ok := c["seq"].(float64); ok {
		m.Seq = types.Int64Value(int64(v))
	} else {
		m.Seq = types.Int64Null()
	}
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else {
		m.IsProtected = types.BoolNull()
	}
	if v, ok := c["url"].(string); ok {
		m.Url = types.StringValue(v)
	} else {
		m.Url = types.StringNull()
	}
	if v, ok := c["cache_level"].(string); ok {
		m.CacheLevel = types.StringValue(v)
	} else {
		m.CacheLevel = types.StringNull()
	}
	if v, ok := c["waf_status"].(bool); ok {
		m.WafStatus = types.BoolValue(v)
	} else {
		m.WafStatus = types.BoolNull()
	}
	if keepConfiguredJSON && !m.Acceleration.IsNull() && !m.Acceleration.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["acceleration"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Acceleration.IsNull() && !m.Acceleration.IsUnknown() &&
				json.Unmarshal([]byte(m.Acceleration.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Acceleration = types.StringValue(string(b))
			}
		}
	} else {
		m.Acceleration = types.StringNull()
	}
	if v, ok := c["slink_status"].(bool); ok {
		m.SlinkStatus = types.BoolValue(v)
	} else {
		m.SlinkStatus = types.BoolNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else {
		m.Status = types.BoolNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else {
		m.CreatedAt = types.StringNull()
	}
	if v, ok := c["updated_at"].(string); ok {
		m.UpdatedAt = types.StringValue(v)
	} else {
		m.UpdatedAt = types.StringNull()
	}
	if v, ok := c["cache_max_age"].(string); ok {
		m.CacheMaxAge = types.StringValue(v)
	} else {
		m.CacheMaxAge = types.StringNull()
	}
	if v, ok := c["cache_any"].(string); ok {
		m.CacheAny = types.StringValue(v)
	} else {
		m.CacheAny = types.StringNull()
	}
	if v, ok := c["cache_cookie"].(string); ok {
		m.CacheCookie = types.StringValue(v)
	} else {
		m.CacheCookie = types.StringNull()
	}
	if v, ok := c["cache_by_device_type"].(bool); ok {
		m.CacheByDeviceType = types.BoolValue(v)
	} else {
		m.CacheByDeviceType = types.BoolNull()
	}
	if v, ok := c["cache_args"].(bool); ok {
		m.CacheArgs = types.BoolValue(v)
	} else {
		m.CacheArgs = types.BoolNull()
	}
	if v, ok := c["cache_arg"].(string); ok {
		m.CacheArg = types.StringValue(v)
	} else {
		m.CacheArg = types.StringNull()
	}
	if v, ok := c["cache_browser"].(string); ok {
		m.CacheBrowser = types.StringValue(v)
	} else {
		m.CacheBrowser = types.StringNull()
	}
	if v, ok := c["cache_bypass_on_cookie"].(bool); ok {
		m.CacheBypassOnCookie = types.BoolValue(v)
	} else {
		m.CacheBypassOnCookie = types.BoolNull()
	}
	if v, ok := c["cache_ignore_vary"].(bool); ok {
		m.CacheIgnoreVary = types.BoolValue(v)
	} else {
		m.CacheIgnoreVary = types.BoolNull()
	}
	if v, ok := c["origin_cache_control"].(bool); ok {
		m.OriginCacheControl = types.BoolValue(v)
	} else {
		m.OriginCacheControl = types.BoolNull()
	}
	if v, ok := c["cors_header"].(string); ok {
		m.CorsHeader = types.StringValue(v)
	} else {
		m.CorsHeader = types.StringNull()
	}
	if v, ok := c["rewrite_url"].(string); ok {
		m.RewriteUrl = types.StringValue(v)
	} else {
		m.RewriteUrl = types.StringNull()
	}
	if v, ok := c["slink_secret"].(string); ok {
		m.SlinkSecret = types.StringValue(v)
	} else {
		m.SlinkSecret = types.StringNull()
	}
	if keepConfiguredJSON && !m.SlinkMd5.IsNull() && !m.SlinkMd5.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["slink_md5"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.SlinkMd5.IsNull() && !m.SlinkMd5.IsUnknown() &&
				json.Unmarshal([]byte(m.SlinkMd5.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.SlinkMd5 = types.StringValue(string(b))
			}
		}
	} else {
		m.SlinkMd5 = types.StringNull()
	}
	if v, ok := c["load_balancer"].(string); ok {
		m.LoadBalancer = types.StringValue(v)
	} else {
		m.LoadBalancer = types.StringNull()
	}
	if v, ok := c["edge_compute_id"].(string); ok {
		m.EdgeComputeId = types.StringValue(v)
	} else {
		m.EdgeComputeId = types.StringNull()
	}
	if keepConfiguredJSON && !m.ImageResize.IsNull() && !m.ImageResize.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["image_resize"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ImageResize.IsNull() && !m.ImageResize.IsUnknown() &&
				json.Unmarshal([]byte(m.ImageResize.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ImageResize = types.StringValue(string(b))
			}
		}
	} else {
		m.ImageResize = types.StringNull()
	}
	if keepConfiguredJSON && !m.SetUpstreamTimeout.IsNull() && !m.SetUpstreamTimeout.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["set_upstream_timeout"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.SetUpstreamTimeout.IsNull() && !m.SetUpstreamTimeout.IsUnknown() &&
				json.Unmarshal([]byte(m.SetUpstreamTimeout.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.SetUpstreamTimeout = types.StringValue(string(b))
			}
		}
	} else {
		m.SetUpstreamTimeout = types.StringNull()
	}
	if keepConfiguredJSON && !m.ReqCustomHeaders.IsNull() && !m.ReqCustomHeaders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["req_custom_headers"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ReqCustomHeaders.IsNull() && !m.ReqCustomHeaders.IsUnknown() &&
				json.Unmarshal([]byte(m.ReqCustomHeaders.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ReqCustomHeaders = types.StringValue(string(b))
			}
		}
	} else {
		m.ReqCustomHeaders = types.StringNull()
	}
	if keepConfiguredJSON && !m.ResCustomHeaders.IsNull() && !m.ResCustomHeaders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["res_custom_headers"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ResCustomHeaders.IsNull() && !m.ResCustomHeaders.IsUnknown() &&
				json.Unmarshal([]byte(m.ResCustomHeaders.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ResCustomHeaders = types.StringValue(string(b))
			}
		}
	} else {
		m.ResCustomHeaders = types.StringNull()
	}
	if keepConfiguredJSON && !m.ReqHideHeaders.IsNull() && !m.ReqHideHeaders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["req_hide_headers"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ReqHideHeaders.IsNull() && !m.ReqHideHeaders.IsUnknown() &&
				json.Unmarshal([]byte(m.ReqHideHeaders.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ReqHideHeaders = types.StringValue(string(b))
			}
		}
	} else {
		m.ReqHideHeaders = types.StringNull()
	}
	if keepConfiguredJSON && !m.ResHideHeaders.IsNull() && !m.ResHideHeaders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["res_hide_headers"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ResHideHeaders.IsNull() && !m.ResHideHeaders.IsUnknown() &&
				json.Unmarshal([]byte(m.ResHideHeaders.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ResHideHeaders = types.StringValue(string(b))
			}
		}
	} else {
		m.ResHideHeaders = types.StringNull()
	}
	if v, ok := c["change_host_header_for_cname_records"].(string); ok {
		m.ChangeHostHeaderForCnameRecords = types.StringValue(v)
	} else {
		m.ChangeHostHeaderForCnameRecords = types.StringNull()
	}
	if keepConfiguredJSON && !m.Redirect.IsNull() && !m.Redirect.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["redirect"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Redirect.IsNull() && !m.Redirect.IsUnknown() &&
				json.Unmarshal([]byte(m.Redirect.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Redirect = types.StringValue(string(b))
			}
		}
	} else {
		m.Redirect = types.StringNull()
	}
}
