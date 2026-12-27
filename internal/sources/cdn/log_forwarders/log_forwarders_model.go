package log_forwarders

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// LogForwardersModel is the Terraform model for log_forwarders.
type LogForwardersModel struct {
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Type           types.String `tfsdk:"type"`
	ConnectionType types.String `tfsdk:"connection_type"`
	DataFormatExpr types.String `tfsdk:"data_format_expr"`
	DataFields     types.String `tfsdk:"data_fields"`
	MaskRules      types.List   `tfsdk:"mask_rules"`
	Settings       types.String `tfsdk:"settings"`
	Status         types.Bool   `tfsdk:"status"`
	Id             types.String `tfsdk:"id"`
	Domain         types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *LogForwardersModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Type.IsNull() && !m.Type.IsUnknown() {
		out["type"] = m.Type.ValueString()
	}
	if !m.ConnectionType.IsNull() && !m.ConnectionType.IsUnknown() {
		out["connection_type"] = m.ConnectionType.ValueString()
	}
	if !m.DataFormatExpr.IsNull() && !m.DataFormatExpr.IsUnknown() {
		out["data_format_expr"] = m.DataFormatExpr.ValueString()
	}
	if !m.DataFields.IsNull() && !m.DataFields.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.DataFields.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("data_fields: invalid JSON: %w", err)
		}
		out["data_fields"] = v
	}
	if !m.MaskRules.IsNull() && !m.MaskRules.IsUnknown() {
		v, err := client.ToAPI(m.MaskRules, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("mask_rules: %w", err)
		}
		out["mask_rules"] = v
	}
	if !m.Settings.IsNull() && !m.Settings.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Settings.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("settings: invalid JSON: %w", err)
		}
		out["settings"] = v
	}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueBool()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *LogForwardersModel) FromMap(c map[string]interface{}) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["connection_type"].(string); ok {
		m.ConnectionType = types.StringValue(v)
	} else if m.ConnectionType.IsUnknown() {
		m.ConnectionType = types.StringNull()
	}
	if v, ok := c["data_format_expr"].(string); ok {
		m.DataFormatExpr = types.StringValue(v)
	} else if m.DataFormatExpr.IsUnknown() {
		m.DataFormatExpr = types.StringNull()
	}
	if v, ok := c["data_fields"]; ok {
		if m.DataFields.IsNull() || m.DataFields.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.DataFields = types.StringValue(string(b))
			}
		}
	} else if m.DataFields.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.DataFields = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.MaskRules = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"pattern": types.StringType,
		"replace": types.StringType,
	}}}, m.MaskRules, c["mask_rules"], true, client.Paths{}).(types.List)
	if v, ok := c["settings"]; ok {
		if m.Settings.IsNull() || m.Settings.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Settings = types.StringValue(string(b))
			}
		}
	} else if m.Settings.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Settings = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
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
func (m *LogForwardersModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if !keepConfigured || m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["connection_type"].(string); ok {
		m.ConnectionType = types.StringValue(v)
	} else if !keepConfigured || m.ConnectionType.IsUnknown() {
		m.ConnectionType = types.StringNull()
	}
	if v, ok := c["data_format_expr"].(string); ok {
		m.DataFormatExpr = types.StringValue(v)
	} else if !keepConfigured || m.DataFormatExpr.IsUnknown() {
		m.DataFormatExpr = types.StringNull()
	}
	if keepConfigured && !m.DataFields.IsNull() && !m.DataFields.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.DataFields = client.JSONString(m.DataFields, c["data_fields"])
	}
	m.MaskRules = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"pattern": types.StringType,
		"replace": types.StringType,
	}}}, m.MaskRules, c["mask_rules"], keepConfigured, client.Paths{}).(types.List)
	if keepConfigured && !m.Settings.IsNull() && !m.Settings.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Settings = client.JSONString(m.Settings, c["settings"])
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *LogForwardersModel) keepPlanned(planned *LogForwardersModel) {
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.ConnectionType = client.KeepKnown(planned.ConnectionType, m.ConnectionType).(types.String)
	m.DataFormatExpr = client.KeepKnown(planned.DataFormatExpr, m.DataFormatExpr).(types.String)
	m.DataFields = client.KeepKnown(planned.DataFields, m.DataFields).(types.String)
	m.MaskRules = client.KeepKnown(planned.MaskRules, m.MaskRules).(types.List)
	m.Settings = client.KeepKnown(planned.Settings, m.Settings).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.Bool)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
