package firewall

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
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
		var v json.RawMessage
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *FirewallSettingsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if !keepConfigured || m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["default_action"].(string); ok {
		m.DefaultAction = types.StringValue(v)
	} else if !keepConfigured || m.DefaultAction.IsUnknown() {
		m.DefaultAction = types.StringNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else if !keepConfigured || m.VerifySni.IsUnknown() {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["skip_global_whitelist"].(bool); ok {
		m.SkipGlobalWhitelist = types.BoolValue(v)
	} else if !keepConfigured || m.SkipGlobalWhitelist.IsUnknown() {
		m.SkipGlobalWhitelist = types.BoolNull()
	}
	if v, ok := c["skip_global_firewall"].(bool); ok {
		m.SkipGlobalFirewall = types.BoolValue(v)
	} else if !keepConfigured || m.SkipGlobalFirewall.IsUnknown() {
		m.SkipGlobalFirewall = types.BoolNull()
	}
	if keepConfigured && !m.DefaultActionDetails.IsNull() && !m.DefaultActionDetails.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.DefaultActionDetails = client.JSONString(m.DefaultActionDetails, c["default_action_details"])
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *FirewallSettingsModel) keepPlanned(planned *FirewallSettingsModel) {
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.DefaultAction = client.KeepKnown(planned.DefaultAction, m.DefaultAction).(types.String)
	m.VerifySni = client.KeepKnown(planned.VerifySni, m.VerifySni).(types.Bool)
	m.SkipGlobalWhitelist = client.KeepKnown(planned.SkipGlobalWhitelist, m.SkipGlobalWhitelist).(types.Bool)
	m.SkipGlobalFirewall = client.KeepKnown(planned.SkipGlobalFirewall, m.SkipGlobalFirewall).(types.Bool)
	m.DefaultActionDetails = client.KeepKnown(planned.DefaultActionDetails, m.DefaultActionDetails).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
