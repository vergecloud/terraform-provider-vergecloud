package page_rules

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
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
	Acceleration                    types.Object `tfsdk:"acceleration"`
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
	SlinkMd5                        types.List   `tfsdk:"slink_md5"`
	LoadBalancer                    types.String `tfsdk:"load_balancer"`
	EdgeComputeId                   types.String `tfsdk:"edge_compute_id"`
	ImageResize                     types.Object `tfsdk:"image_resize"`
	SetUpstreamTimeout              types.Object `tfsdk:"set_upstream_timeout"`
	ReqCustomHeaders                types.List   `tfsdk:"req_custom_headers"`
	ResCustomHeaders                types.List   `tfsdk:"res_custom_headers"`
	ReqHideHeaders                  types.List   `tfsdk:"req_hide_headers"`
	ResHideHeaders                  types.List   `tfsdk:"res_hide_headers"`
	ChangeHostHeaderForCnameRecords types.String `tfsdk:"change_host_header_for_cname_records"`
	Redirect                        types.Object `tfsdk:"redirect"`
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
		v, err := client.ToAPI(m.Acceleration, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("acceleration: %w", err)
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
		v, err := client.ToAPI(m.SlinkMd5, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("slink_md5: %w", err)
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
		v, err := client.ToAPI(m.ImageResize, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("image_resize: %w", err)
		}
		out["image_resize"] = v
	}
	if !m.SetUpstreamTimeout.IsNull() && !m.SetUpstreamTimeout.IsUnknown() {
		v, err := client.ToAPI(m.SetUpstreamTimeout, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("set_upstream_timeout: %w", err)
		}
		out["set_upstream_timeout"] = v
	}
	if !m.ReqCustomHeaders.IsNull() && !m.ReqCustomHeaders.IsUnknown() {
		v, err := client.ToAPI(m.ReqCustomHeaders, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("req_custom_headers: %w", err)
		}
		out["req_custom_headers"] = v
	}
	if !m.ResCustomHeaders.IsNull() && !m.ResCustomHeaders.IsUnknown() {
		v, err := client.ToAPI(m.ResCustomHeaders, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("res_custom_headers: %w", err)
		}
		out["res_custom_headers"] = v
	}
	if !m.ReqHideHeaders.IsNull() && !m.ReqHideHeaders.IsUnknown() {
		v, err := client.ToAPI(m.ReqHideHeaders, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("req_hide_headers: %w", err)
		}
		out["req_hide_headers"] = v
	}
	if !m.ResHideHeaders.IsNull() && !m.ResHideHeaders.IsUnknown() {
		v, err := client.ToAPI(m.ResHideHeaders, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("res_hide_headers: %w", err)
		}
		out["res_hide_headers"] = v
	}
	if !m.ChangeHostHeaderForCnameRecords.IsNull() && !m.ChangeHostHeaderForCnameRecords.IsUnknown() {
		out["change_host_header_for_cname_records"] = m.ChangeHostHeaderForCnameRecords.ValueString()
	}
	if !m.Redirect.IsNull() && !m.Redirect.IsUnknown() {
		v, err := client.ToAPI(m.Redirect, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("redirect: %w", err)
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
	if v, ok := client.Int64(c["seq"]); ok {
		m.Seq = types.Int64Value(v)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Acceleration = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"status":     types.StringType,
		"extensions": types.ListType{ElemType: types.StringType},
	}}, m.Acceleration, c["acceleration"], true, client.Paths{}).(types.Object)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.SlinkMd5 = client.FromAPI(types.ListType{ElemType: types.StringType}, m.SlinkMd5, c["slink_md5"], true, client.Paths{}).(types.List)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ImageResize = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"status":     types.StringType,
		"height_by":  types.StringType,
		"width_by":   types.StringType,
		"mode":       types.StringType,
		"mode_by":    types.StringType,
		"quality_by": types.StringType,
	}}, m.ImageResize, c["image_resize"], true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.SetUpstreamTimeout = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"connect_timeout": types.Int64Type,
		"read_timeout":    types.Int64Type,
		"send_timeout":    types.Int64Type,
	}}, m.SetUpstreamTimeout, c["set_upstream_timeout"], true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ReqCustomHeaders = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	}}}, m.ReqCustomHeaders, c["req_custom_headers"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ResCustomHeaders = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	}}}, m.ResCustomHeaders, c["res_custom_headers"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ReqHideHeaders = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ReqHideHeaders, c["req_hide_headers"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ResHideHeaders = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ResHideHeaders, c["res_hide_headers"], true, client.Paths{}).(types.List)
	if v, ok := c["change_host_header_for_cname_records"].(string); ok {
		m.ChangeHostHeaderForCnameRecords = types.StringValue(v)
	} else if m.ChangeHostHeaderForCnameRecords.IsUnknown() {
		m.ChangeHostHeaderForCnameRecords = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Redirect = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"enable":      types.BoolType,
		"status_code": types.Int64Type,
		"url":         types.StringType,
	}}, m.Redirect, c["redirect"], true, client.Paths{}).(types.Object)
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *PageRulesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["domain_id"].(string); ok {
		m.DomainId = types.StringValue(v)
	} else if !keepConfigured || m.DomainId.IsUnknown() {
		m.DomainId = types.StringNull()
	}
	if v, ok := client.Int64(c["seq"]); ok {
		m.Seq = types.Int64Value(v)
	} else if !keepConfigured || m.Seq.IsUnknown() {
		m.Seq = types.Int64Null()
	}
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else if !keepConfigured || m.IsProtected.IsUnknown() {
		m.IsProtected = types.BoolNull()
	}
	if v, ok := c["url"].(string); ok {
		m.Url = types.StringValue(v)
	} else if !keepConfigured || m.Url.IsUnknown() {
		m.Url = types.StringNull()
	}
	if v, ok := c["cache_level"].(string); ok {
		m.CacheLevel = types.StringValue(v)
	} else if !keepConfigured || m.CacheLevel.IsUnknown() {
		m.CacheLevel = types.StringNull()
	}
	if v, ok := c["waf_status"].(bool); ok {
		m.WafStatus = types.BoolValue(v)
	} else if !keepConfigured || m.WafStatus.IsUnknown() {
		m.WafStatus = types.BoolNull()
	}
	m.Acceleration = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"status":     types.StringType,
		"extensions": types.ListType{ElemType: types.StringType},
	}}, m.Acceleration, c["acceleration"], keepConfigured, client.Paths{}).(types.Object)
	if v, ok := c["slink_status"].(bool); ok {
		m.SlinkStatus = types.BoolValue(v)
	} else if !keepConfigured || m.SlinkStatus.IsUnknown() {
		m.SlinkStatus = types.BoolNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else if !keepConfigured || m.CreatedAt.IsUnknown() {
		m.CreatedAt = types.StringNull()
	}
	if v, ok := c["updated_at"].(string); ok {
		m.UpdatedAt = types.StringValue(v)
	} else if !keepConfigured || m.UpdatedAt.IsUnknown() {
		m.UpdatedAt = types.StringNull()
	}
	if v, ok := c["cache_max_age"].(string); ok {
		m.CacheMaxAge = types.StringValue(v)
	} else if !keepConfigured || m.CacheMaxAge.IsUnknown() {
		m.CacheMaxAge = types.StringNull()
	}
	if v, ok := c["cache_any"].(string); ok {
		m.CacheAny = types.StringValue(v)
	} else if !keepConfigured || m.CacheAny.IsUnknown() {
		m.CacheAny = types.StringNull()
	}
	if v, ok := c["cache_cookie"].(string); ok {
		m.CacheCookie = types.StringValue(v)
	} else if !keepConfigured || m.CacheCookie.IsUnknown() {
		m.CacheCookie = types.StringNull()
	}
	if v, ok := c["cache_by_device_type"].(bool); ok {
		m.CacheByDeviceType = types.BoolValue(v)
	} else if !keepConfigured || m.CacheByDeviceType.IsUnknown() {
		m.CacheByDeviceType = types.BoolNull()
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
	if v, ok := c["cache_ignore_vary"].(bool); ok {
		m.CacheIgnoreVary = types.BoolValue(v)
	} else if !keepConfigured || m.CacheIgnoreVary.IsUnknown() {
		m.CacheIgnoreVary = types.BoolNull()
	}
	if v, ok := c["origin_cache_control"].(bool); ok {
		m.OriginCacheControl = types.BoolValue(v)
	} else if !keepConfigured || m.OriginCacheControl.IsUnknown() {
		m.OriginCacheControl = types.BoolNull()
	}
	if v, ok := c["cors_header"].(string); ok {
		m.CorsHeader = types.StringValue(v)
	} else if !keepConfigured || m.CorsHeader.IsUnknown() {
		m.CorsHeader = types.StringNull()
	}
	if v, ok := c["rewrite_url"].(string); ok {
		m.RewriteUrl = types.StringValue(v)
	} else if !keepConfigured || m.RewriteUrl.IsUnknown() {
		m.RewriteUrl = types.StringNull()
	}
	if v, ok := c["slink_secret"].(string); ok {
		m.SlinkSecret = types.StringValue(v)
	} else if !keepConfigured || m.SlinkSecret.IsUnknown() {
		m.SlinkSecret = types.StringNull()
	}
	m.SlinkMd5 = client.FromAPI(types.ListType{ElemType: types.StringType}, m.SlinkMd5, c["slink_md5"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := c["load_balancer"].(string); ok {
		m.LoadBalancer = types.StringValue(v)
	} else if !keepConfigured || m.LoadBalancer.IsUnknown() {
		m.LoadBalancer = types.StringNull()
	}
	if v, ok := c["edge_compute_id"].(string); ok {
		m.EdgeComputeId = types.StringValue(v)
	} else if !keepConfigured || m.EdgeComputeId.IsUnknown() {
		m.EdgeComputeId = types.StringNull()
	}
	m.ImageResize = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"status":     types.StringType,
		"height_by":  types.StringType,
		"width_by":   types.StringType,
		"mode":       types.StringType,
		"mode_by":    types.StringType,
		"quality_by": types.StringType,
	}}, m.ImageResize, c["image_resize"], keepConfigured, client.Paths{}).(types.Object)
	m.SetUpstreamTimeout = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"connect_timeout": types.Int64Type,
		"read_timeout":    types.Int64Type,
		"send_timeout":    types.Int64Type,
	}}, m.SetUpstreamTimeout, c["set_upstream_timeout"], keepConfigured, client.Paths{}).(types.Object)
	m.ReqCustomHeaders = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	}}}, m.ReqCustomHeaders, c["req_custom_headers"], keepConfigured, client.Paths{}).(types.List)
	m.ResCustomHeaders = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	}}}, m.ResCustomHeaders, c["res_custom_headers"], keepConfigured, client.Paths{}).(types.List)
	m.ReqHideHeaders = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ReqHideHeaders, c["req_hide_headers"], keepConfigured, client.Paths{}).(types.List)
	m.ResHideHeaders = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ResHideHeaders, c["res_hide_headers"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := c["change_host_header_for_cname_records"].(string); ok {
		m.ChangeHostHeaderForCnameRecords = types.StringValue(v)
	} else if !keepConfigured || m.ChangeHostHeaderForCnameRecords.IsUnknown() {
		m.ChangeHostHeaderForCnameRecords = types.StringNull()
	}
	m.Redirect = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"enable":      types.BoolType,
		"status_code": types.Int64Type,
		"url":         types.StringType,
	}}, m.Redirect, c["redirect"], keepConfigured, client.Paths{}).(types.Object)
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *PageRulesModel) keepPlanned(planned *PageRulesModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.DomainId = client.KeepKnown(planned.DomainId, m.DomainId).(types.String)
	m.Seq = client.KeepKnown(planned.Seq, m.Seq).(types.Int64)
	m.IsProtected = client.KeepKnown(planned.IsProtected, m.IsProtected).(types.Bool)
	m.Url = client.KeepKnown(planned.Url, m.Url).(types.String)
	m.CacheLevel = client.KeepKnown(planned.CacheLevel, m.CacheLevel).(types.String)
	m.WafStatus = client.KeepKnown(planned.WafStatus, m.WafStatus).(types.Bool)
	m.Acceleration = client.KeepKnown(planned.Acceleration, m.Acceleration).(types.Object)
	m.SlinkStatus = client.KeepKnown(planned.SlinkStatus, m.SlinkStatus).(types.Bool)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.Bool)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.CacheMaxAge = client.KeepKnown(planned.CacheMaxAge, m.CacheMaxAge).(types.String)
	m.CacheAny = client.KeepKnown(planned.CacheAny, m.CacheAny).(types.String)
	m.CacheCookie = client.KeepKnown(planned.CacheCookie, m.CacheCookie).(types.String)
	m.CacheByDeviceType = client.KeepKnown(planned.CacheByDeviceType, m.CacheByDeviceType).(types.Bool)
	m.CacheArgs = client.KeepKnown(planned.CacheArgs, m.CacheArgs).(types.Bool)
	m.CacheArg = client.KeepKnown(planned.CacheArg, m.CacheArg).(types.String)
	m.CacheBrowser = client.KeepKnown(planned.CacheBrowser, m.CacheBrowser).(types.String)
	m.CacheBypassOnCookie = client.KeepKnown(planned.CacheBypassOnCookie, m.CacheBypassOnCookie).(types.Bool)
	m.CacheIgnoreVary = client.KeepKnown(planned.CacheIgnoreVary, m.CacheIgnoreVary).(types.Bool)
	m.OriginCacheControl = client.KeepKnown(planned.OriginCacheControl, m.OriginCacheControl).(types.Bool)
	m.CorsHeader = client.KeepKnown(planned.CorsHeader, m.CorsHeader).(types.String)
	m.RewriteUrl = client.KeepKnown(planned.RewriteUrl, m.RewriteUrl).(types.String)
	m.SlinkSecret = client.KeepKnown(planned.SlinkSecret, m.SlinkSecret).(types.String)
	m.SlinkMd5 = client.KeepKnown(planned.SlinkMd5, m.SlinkMd5).(types.List)
	m.LoadBalancer = client.KeepKnown(planned.LoadBalancer, m.LoadBalancer).(types.String)
	m.EdgeComputeId = client.KeepKnown(planned.EdgeComputeId, m.EdgeComputeId).(types.String)
	m.ImageResize = client.KeepKnown(planned.ImageResize, m.ImageResize).(types.Object)
	m.SetUpstreamTimeout = client.KeepKnown(planned.SetUpstreamTimeout, m.SetUpstreamTimeout).(types.Object)
	m.ReqCustomHeaders = client.KeepKnown(planned.ReqCustomHeaders, m.ReqCustomHeaders).(types.List)
	m.ResCustomHeaders = client.KeepKnown(planned.ResCustomHeaders, m.ResCustomHeaders).(types.List)
	m.ReqHideHeaders = client.KeepKnown(planned.ReqHideHeaders, m.ReqHideHeaders).(types.List)
	m.ResHideHeaders = client.KeepKnown(planned.ResHideHeaders, m.ResHideHeaders).(types.List)
	m.ChangeHostHeaderForCnameRecords = client.KeepKnown(planned.ChangeHostHeaderForCnameRecords, m.ChangeHostHeaderForCnameRecords).(types.String)
	m.Redirect = client.KeepKnown(planned.Redirect, m.Redirect).(types.Object)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
