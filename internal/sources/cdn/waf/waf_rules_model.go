package waf

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// WafRulesModel is the Terraform model for waf_rules.
type WafRulesModel struct {
	Id          types.String `tfsdk:"id"`
	UrlPattern  types.String `tfsdk:"url_pattern"`
	Sources     types.String `tfsdk:"sources"`
	Action      types.String `tfsdk:"action"`
	Description types.String `tfsdk:"description"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	Exceptions  types.String `tfsdk:"exceptions"`
	Domain      types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *WafRulesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.UrlPattern.IsNull() && !m.UrlPattern.IsUnknown() {
		out["url_pattern"] = m.UrlPattern.ValueString()
	}
	if !m.Sources.IsNull() && !m.Sources.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Sources.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("sources: invalid JSON: %w", err)
		}
		out["sources"] = v
	}
	if !m.Action.IsNull() && !m.Action.IsUnknown() {
		out["action"] = m.Action.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.IsEnabled.IsNull() && !m.IsEnabled.IsUnknown() {
		out["is_enabled"] = m.IsEnabled.ValueBool()
	}
	if !m.Exceptions.IsNull() && !m.Exceptions.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Exceptions.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("exceptions: invalid JSON: %w", err)
		}
		out["exceptions"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *WafRulesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else if m.UrlPattern.IsUnknown() {
		m.UrlPattern = types.StringNull()
	}
	if v, ok := c["sources"]; ok {
		if m.Sources.IsNull() || m.Sources.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Sources = types.StringValue(string(b))
			}
		}
	} else if m.Sources.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Sources = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else if m.Action.IsUnknown() {
		m.Action = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["exceptions"]; ok {
		if m.Exceptions.IsNull() || m.Exceptions.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Exceptions = types.StringValue(string(b))
			}
		}
	} else if m.Exceptions.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Exceptions = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *WafRulesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else {
		m.UrlPattern = types.StringNull()
	}
	if keepConfiguredJSON && !m.Sources.IsNull() && !m.Sources.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["sources"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Sources.IsNull() && !m.Sources.IsUnknown() &&
				json.Unmarshal([]byte(m.Sources.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Sources = types.StringValue(string(b))
			}
		}
	} else {
		m.Sources = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else {
		m.Action = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else {
		m.Description = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if keepConfiguredJSON && !m.Exceptions.IsNull() && !m.Exceptions.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["exceptions"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Exceptions.IsNull() && !m.Exceptions.IsUnknown() &&
				json.Unmarshal([]byte(m.Exceptions.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Exceptions = types.StringValue(string(b))
			}
		}
	} else {
		m.Exceptions = types.StringNull()
	}
}
