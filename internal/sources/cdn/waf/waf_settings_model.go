package waf

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// WafSettingsModel is the Terraform model for waf_settings.
type WafSettingsModel struct {
	IsEnabled    types.Bool   `tfsdk:"is_enabled"`
	Mode         types.String `tfsdk:"mode"`
	LogRedaction types.String `tfsdk:"log_redaction"`
	Packages     types.String `tfsdk:"packages"`
	Domain       types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *WafSettingsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Mode.IsNull() && !m.Mode.IsUnknown() {
		out["mode"] = m.Mode.ValueString()
	}
	if !m.LogRedaction.IsNull() && !m.LogRedaction.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.LogRedaction.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("log_redaction: invalid JSON: %w", err)
		}
		out["log_redaction"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *WafSettingsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["mode"].(string); ok {
		m.Mode = types.StringValue(v)
	} else if m.Mode.IsUnknown() {
		m.Mode = types.StringNull()
	}
	if v, ok := c["log_redaction"]; ok {
		if m.LogRedaction.IsNull() || m.LogRedaction.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.LogRedaction = types.StringValue(string(b))
			}
		}
	} else if m.LogRedaction.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.LogRedaction = types.StringNull()
	}
	if v, ok := c["packages"]; ok {
		if m.Packages.IsNull() || m.Packages.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Packages = types.StringValue(string(b))
			}
		}
	} else if m.Packages.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Packages = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *WafSettingsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["mode"].(string); ok {
		m.Mode = types.StringValue(v)
	} else {
		m.Mode = types.StringNull()
	}
	if keepConfiguredJSON && !m.LogRedaction.IsNull() && !m.LogRedaction.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["log_redaction"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.LogRedaction.IsNull() && !m.LogRedaction.IsUnknown() &&
				json.Unmarshal([]byte(m.LogRedaction.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.LogRedaction = types.StringValue(string(b))
			}
		}
	} else {
		m.LogRedaction = types.StringNull()
	}
	if keepConfiguredJSON && !m.Packages.IsNull() && !m.Packages.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["packages"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Packages.IsNull() && !m.Packages.IsUnknown() &&
				json.Unmarshal([]byte(m.Packages.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Packages = types.StringValue(string(b))
			}
		}
	} else {
		m.Packages = types.StringNull()
	}
}
