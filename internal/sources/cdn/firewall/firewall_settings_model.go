package firewall

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// FirewallSettingsModel is the Terraform model for firewall_settings.
type FirewallSettingsModel struct {
	IsEnabled            types.Bool   `tfsdk:"is_enabled"`
	DefaultAction        types.String `tfsdk:"default_action"`
	VerifySni            types.Bool   `tfsdk:"verify_sni"`
	SkipGlobalWhitelist  types.Bool   `tfsdk:"skip_global_whitelist"`
	SkipGlobalFirewall   types.Bool   `tfsdk:"skip_global_firewall"`
	DefaultActionDetails types.String `tfsdk:"default_action_details"`
	Domain               types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *FirewallSettingsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.DefaultAction.IsNull() && !m.DefaultAction.IsUnknown() {
		out["default_action"] = m.DefaultAction.ValueString()
	}
	if !m.VerifySni.IsNull() && !m.VerifySni.IsUnknown() {
		out["verify_sni"] = m.VerifySni.ValueBool()
	}
	if !m.SkipGlobalWhitelist.IsNull() && !m.SkipGlobalWhitelist.IsUnknown() {
		out["skip_global_whitelist"] = m.SkipGlobalWhitelist.ValueBool()
	}
	if !m.SkipGlobalFirewall.IsNull() && !m.SkipGlobalFirewall.IsUnknown() {
		out["skip_global_firewall"] = m.SkipGlobalFirewall.ValueBool()
	}
	if !m.DefaultActionDetails.IsNull() && !m.DefaultActionDetails.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.DefaultActionDetails.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("default_action_details: invalid JSON: %w", err)
		}
		out["default_action_details"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *FirewallSettingsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["default_action"].(string); ok {
		m.DefaultAction = types.StringValue(v)
	} else if m.DefaultAction.IsUnknown() {
		m.DefaultAction = types.StringNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else if m.VerifySni.IsUnknown() {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["skip_global_whitelist"].(bool); ok {
		m.SkipGlobalWhitelist = types.BoolValue(v)
	} else if m.SkipGlobalWhitelist.IsUnknown() {
		m.SkipGlobalWhitelist = types.BoolNull()
	}
	if v, ok := c["skip_global_firewall"].(bool); ok {
		m.SkipGlobalFirewall = types.BoolValue(v)
	} else if m.SkipGlobalFirewall.IsUnknown() {
		m.SkipGlobalFirewall = types.BoolNull()
	}
	if v, ok := c["default_action_details"]; ok {
		if m.DefaultActionDetails.IsNull() || m.DefaultActionDetails.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.DefaultActionDetails = types.StringValue(string(b))
			}
		}
	} else if m.DefaultActionDetails.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.DefaultActionDetails = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *FirewallSettingsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["default_action"].(string); ok {
		m.DefaultAction = types.StringValue(v)
	} else {
		m.DefaultAction = types.StringNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["skip_global_whitelist"].(bool); ok {
		m.SkipGlobalWhitelist = types.BoolValue(v)
	} else {
		m.SkipGlobalWhitelist = types.BoolNull()
	}
	if v, ok := c["skip_global_firewall"].(bool); ok {
		m.SkipGlobalFirewall = types.BoolValue(v)
	} else {
		m.SkipGlobalFirewall = types.BoolNull()
	}
	if keepConfiguredJSON && !m.DefaultActionDetails.IsNull() && !m.DefaultActionDetails.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["default_action_details"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.DefaultActionDetails.IsNull() && !m.DefaultActionDetails.IsUnknown() &&
				json.Unmarshal([]byte(m.DefaultActionDetails.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.DefaultActionDetails = types.StringValue(string(b))
			}
		}
	} else {
		m.DefaultActionDetails = types.StringNull()
	}
}
