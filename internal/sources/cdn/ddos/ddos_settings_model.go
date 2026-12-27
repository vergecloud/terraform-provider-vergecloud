package ddos

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// DdosSettingsModel is the Terraform model for ddos_settings.
type DdosSettingsModel struct {
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	ProtectionMode types.String `tfsdk:"protection_mode"`
	CaptchaService types.String `tfsdk:"captcha_service"`
	Ttl            types.Int64  `tfsdk:"ttl"`
	HttpsOnly      types.Bool   `tfsdk:"https_only"`
	Preflight      types.Object `tfsdk:"preflight"`
	Domain         types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *DdosSettingsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.ProtectionMode.IsNull() && !m.ProtectionMode.IsUnknown() {
		out["protection_mode"] = m.ProtectionMode.ValueString()
	}
	if !m.CaptchaService.IsNull() && !m.CaptchaService.IsUnknown() {
		out["captcha_service"] = m.CaptchaService.ValueString()
	}
	if !m.Ttl.IsNull() && !m.Ttl.IsUnknown() {
		out["ttl"] = m.Ttl.ValueInt64()
	}
	if !m.HttpsOnly.IsNull() && !m.HttpsOnly.IsUnknown() {
		out["https_only"] = m.HttpsOnly.ValueBool()
	}
	if !m.Preflight.IsNull() && !m.Preflight.IsUnknown() {
		v, err := client.ToAPI(m.Preflight, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("preflight: %w", err)
		}
		out["preflight"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *DdosSettingsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["protection_mode"].(string); ok {
		m.ProtectionMode = types.StringValue(v)
	} else if m.ProtectionMode.IsUnknown() {
		m.ProtectionMode = types.StringNull()
	}
	if v, ok := c["captcha_service"].(string); ok {
		m.CaptchaService = types.StringValue(v)
	} else if m.CaptchaService.IsUnknown() {
		m.CaptchaService = types.StringNull()
	}
	if v, ok := client.Int64(c["ttl"]); ok {
		m.Ttl = types.Int64Value(v)
	} else if m.Ttl.IsUnknown() {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["https_only"].(bool); ok {
		m.HttpsOnly = types.BoolValue(v)
	} else if m.HttpsOnly.IsUnknown() {
		m.HttpsOnly = types.BoolNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Preflight = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"access_origin":         types.StringType,
		"access_credentials":    types.StringType,
		"access_methods":        types.ListType{ElemType: types.StringType},
		"access_headers":        types.StringType,
		"access_expose_headers": types.StringType,
	}}, m.Preflight, c["preflight"], true, client.Paths{}).(types.Object)
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *DdosSettingsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if !keepConfigured || m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["protection_mode"].(string); ok {
		m.ProtectionMode = types.StringValue(v)
	} else if !keepConfigured || m.ProtectionMode.IsUnknown() {
		m.ProtectionMode = types.StringNull()
	}
	if v, ok := c["captcha_service"].(string); ok {
		m.CaptchaService = types.StringValue(v)
	} else if !keepConfigured || m.CaptchaService.IsUnknown() {
		m.CaptchaService = types.StringNull()
	}
	if v, ok := client.Int64(c["ttl"]); ok {
		m.Ttl = types.Int64Value(v)
	} else if !keepConfigured || m.Ttl.IsUnknown() {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["https_only"].(bool); ok {
		m.HttpsOnly = types.BoolValue(v)
	} else if !keepConfigured || m.HttpsOnly.IsUnknown() {
		m.HttpsOnly = types.BoolNull()
	}
	m.Preflight = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"access_origin":         types.StringType,
		"access_credentials":    types.StringType,
		"access_methods":        types.ListType{ElemType: types.StringType},
		"access_headers":        types.StringType,
		"access_expose_headers": types.StringType,
	}}, m.Preflight, c["preflight"], keepConfigured, client.Paths{}).(types.Object)
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *DdosSettingsModel) keepPlanned(planned *DdosSettingsModel) {
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.ProtectionMode = client.KeepKnown(planned.ProtectionMode, m.ProtectionMode).(types.String)
	m.CaptchaService = client.KeepKnown(planned.CaptchaService, m.CaptchaService).(types.String)
	m.Ttl = client.KeepKnown(planned.Ttl, m.Ttl).(types.Int64)
	m.HttpsOnly = client.KeepKnown(planned.HttpsOnly, m.HttpsOnly).(types.Bool)
	m.Preflight = client.KeepKnown(planned.Preflight, m.Preflight).(types.Object)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
