package waf

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// WafSettingsModel is the Terraform model for waf_settings.
type WafSettingsModel struct {
	IsEnabled    types.Bool   `tfsdk:"is_enabled"`
	Mode         types.String `tfsdk:"mode"`
	LogRedaction types.Object `tfsdk:"log_redaction"`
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
		v, err := client.ToAPI(m.LogRedaction, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("log_redaction: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.LogRedaction = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"cookies":            types.ListType{ElemType: types.StringType},
		"headers":            types.ListType{ElemType: types.StringType},
		"all_headers":        types.BoolType,
		"body":               types.BoolType,
		"records":            types.BoolType,
		"replacement_string": types.StringType,
	}}, m.LogRedaction, c["log_redaction"], true, client.Paths{}).(types.Object)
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *WafSettingsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if !keepConfigured || m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["mode"].(string); ok {
		m.Mode = types.StringValue(v)
	} else if !keepConfigured || m.Mode.IsUnknown() {
		m.Mode = types.StringNull()
	}
	m.LogRedaction = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"cookies":            types.ListType{ElemType: types.StringType},
		"headers":            types.ListType{ElemType: types.StringType},
		"all_headers":        types.BoolType,
		"body":               types.BoolType,
		"records":            types.BoolType,
		"replacement_string": types.StringType,
	}}, m.LogRedaction, c["log_redaction"], keepConfigured, client.Paths{}).(types.Object)
	if keepConfigured && !m.Packages.IsNull() && !m.Packages.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Packages = client.JSONString(m.Packages, c["packages"])
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *WafSettingsModel) keepPlanned(planned *WafSettingsModel) {
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.Mode = client.KeepKnown(planned.Mode, m.Mode).(types.String)
	m.LogRedaction = client.KeepKnown(planned.LogRedaction, m.LogRedaction).(types.Object)
	m.Packages = client.KeepKnown(planned.Packages, m.Packages).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
