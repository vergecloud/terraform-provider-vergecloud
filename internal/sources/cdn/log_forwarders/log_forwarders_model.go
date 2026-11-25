package log_forwarders

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// LogForwardersModel is the Terraform model for log_forwarders.
type LogForwardersModel struct {
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Type           types.String `tfsdk:"type"`
	ConnectionType types.String `tfsdk:"connection_type"`
	DataFormatExpr types.String `tfsdk:"data_format_expr"`
	DataFields     types.String `tfsdk:"data_fields"`
	MaskRules      types.String `tfsdk:"mask_rules"`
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.DataFields.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("data_fields: invalid JSON: %w", err)
		}
		out["data_fields"] = v
	}
	if !m.MaskRules.IsNull() && !m.MaskRules.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.MaskRules.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("mask_rules: invalid JSON: %w", err)
		}
		out["mask_rules"] = v
	}
	if !m.Settings.IsNull() && !m.Settings.IsUnknown() {
		var v interface{}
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
	if v, ok := c["mask_rules"]; ok {
		if m.MaskRules.IsNull() || m.MaskRules.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.MaskRules = types.StringValue(string(b))
			}
		}
	} else if m.MaskRules.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.MaskRules = types.StringNull()
	}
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
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *LogForwardersModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else {
		m.Description = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else {
		m.Type = types.StringNull()
	}
	if v, ok := c["connection_type"].(string); ok {
		m.ConnectionType = types.StringValue(v)
	} else {
		m.ConnectionType = types.StringNull()
	}
	if v, ok := c["data_format_expr"].(string); ok {
		m.DataFormatExpr = types.StringValue(v)
	} else {
		m.DataFormatExpr = types.StringNull()
	}
	if keepConfiguredJSON && !m.DataFields.IsNull() && !m.DataFields.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["data_fields"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.DataFields.IsNull() && !m.DataFields.IsUnknown() &&
				json.Unmarshal([]byte(m.DataFields.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.DataFields = types.StringValue(string(b))
			}
		}
	} else {
		m.DataFields = types.StringNull()
	}
	if keepConfiguredJSON && !m.MaskRules.IsNull() && !m.MaskRules.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["mask_rules"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.MaskRules.IsNull() && !m.MaskRules.IsUnknown() &&
				json.Unmarshal([]byte(m.MaskRules.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.MaskRules = types.StringValue(string(b))
			}
		}
	} else {
		m.MaskRules = types.StringNull()
	}
	if keepConfiguredJSON && !m.Settings.IsNull() && !m.Settings.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["settings"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Settings.IsNull() && !m.Settings.IsUnknown() &&
				json.Unmarshal([]byte(m.Settings.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Settings = types.StringValue(string(b))
			}
		}
	} else {
		m.Settings = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else {
		m.Status = types.BoolNull()
	}
}
