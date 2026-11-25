package ddos

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DdosSettingsModel is the Terraform model for ddos_settings.
type DdosSettingsModel struct {
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	ProtectionMode types.String `tfsdk:"protection_mode"`
	CaptchaService types.String `tfsdk:"captcha_service"`
	SiteKey        types.String `tfsdk:"site_key"`
	SecretKey      types.String `tfsdk:"secret_key"`
	Ttl            types.Int64  `tfsdk:"ttl"`
	HttpsOnly      types.Bool   `tfsdk:"https_only"`
	Preflight      types.String `tfsdk:"preflight"`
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
	if !m.SiteKey.IsNull() && !m.SiteKey.IsUnknown() {
		out["site_key"] = m.SiteKey.ValueString()
	}
	if !m.SecretKey.IsNull() && !m.SecretKey.IsUnknown() {
		out["secret_key"] = m.SecretKey.ValueString()
	}
	if !m.Ttl.IsNull() && !m.Ttl.IsUnknown() {
		out["ttl"] = m.Ttl.ValueInt64()
	}
	if !m.HttpsOnly.IsNull() && !m.HttpsOnly.IsUnknown() {
		out["https_only"] = m.HttpsOnly.ValueBool()
	}
	if !m.Preflight.IsNull() && !m.Preflight.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Preflight.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("preflight: invalid JSON: %w", err)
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
	if v, ok := c["site_key"].(string); ok {
		m.SiteKey = types.StringValue(v)
	} else if m.SiteKey.IsUnknown() {
		m.SiteKey = types.StringNull()
	}
	if v, ok := c["secret_key"].(string); ok {
		m.SecretKey = types.StringValue(v)
	} else if m.SecretKey.IsUnknown() {
		m.SecretKey = types.StringNull()
	}
	if v, ok := c["ttl"].(float64); ok {
		m.Ttl = types.Int64Value(int64(v))
	} else if m.Ttl.IsUnknown() {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["https_only"].(bool); ok {
		m.HttpsOnly = types.BoolValue(v)
	} else if m.HttpsOnly.IsUnknown() {
		m.HttpsOnly = types.BoolNull()
	}
	if v, ok := c["preflight"]; ok {
		if m.Preflight.IsNull() || m.Preflight.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Preflight = types.StringValue(string(b))
			}
		}
	} else if m.Preflight.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Preflight = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *DdosSettingsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["protection_mode"].(string); ok {
		m.ProtectionMode = types.StringValue(v)
	} else {
		m.ProtectionMode = types.StringNull()
	}
	if v, ok := c["captcha_service"].(string); ok {
		m.CaptchaService = types.StringValue(v)
	} else {
		m.CaptchaService = types.StringNull()
	}
	if v, ok := c["site_key"].(string); ok {
		m.SiteKey = types.StringValue(v)
	} else {
		m.SiteKey = types.StringNull()
	}
	if v, ok := c["secret_key"].(string); ok {
		m.SecretKey = types.StringValue(v)
	} else {
		m.SecretKey = types.StringNull()
	}
	if v, ok := c["ttl"].(float64); ok {
		m.Ttl = types.Int64Value(int64(v))
	} else {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["https_only"].(bool); ok {
		m.HttpsOnly = types.BoolValue(v)
	} else {
		m.HttpsOnly = types.BoolNull()
	}
	if keepConfiguredJSON && !m.Preflight.IsNull() && !m.Preflight.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["preflight"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Preflight.IsNull() && !m.Preflight.IsUnknown() &&
				json.Unmarshal([]byte(m.Preflight.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Preflight = types.StringValue(string(b))
			}
		}
	} else {
		m.Preflight = types.StringNull()
	}
}
