package list

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ListsModel is the Terraform model for lists.
type ListsModel struct {
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Namespace    types.String `tfsdk:"namespace"`
	Type         types.String `tfsdk:"type"`
	Scope        types.String `tfsdk:"scope"`
	Values       types.String `tfsdk:"values"`
	AllowedPlans types.String `tfsdk:"allowed_plans"`
	CreatedAt    types.String `tfsdk:"created_at"`
	UpdatedAt    types.String `tfsdk:"updated_at"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *ListsModel) ToBody() (map[string]interface{}, error) {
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
	if !m.Values.IsNull() && !m.Values.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Values.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("values: invalid JSON: %w", err)
		}
		out["values"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *ListsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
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
	if v, ok := c["namespace"].(string); ok {
		m.Namespace = types.StringValue(v)
	} else if m.Namespace.IsUnknown() {
		m.Namespace = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["scope"].(string); ok {
		m.Scope = types.StringValue(v)
	} else if m.Scope.IsUnknown() {
		m.Scope = types.StringNull()
	}
	if v, ok := c["values"]; ok {
		if m.Values.IsNull() || m.Values.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Values = types.StringValue(string(b))
			}
		}
	} else if m.Values.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Values = types.StringNull()
	}
	if v, ok := c["allowed_plans"]; ok {
		if m.AllowedPlans.IsNull() || m.AllowedPlans.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.AllowedPlans = types.StringValue(string(b))
			}
		}
	} else if m.AllowedPlans.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.AllowedPlans = types.StringNull()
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
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *ListsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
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
	if v, ok := c["namespace"].(string); ok {
		m.Namespace = types.StringValue(v)
	} else {
		m.Namespace = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else {
		m.Type = types.StringNull()
	}
	if v, ok := c["scope"].(string); ok {
		m.Scope = types.StringValue(v)
	} else {
		m.Scope = types.StringNull()
	}
	if keepConfiguredJSON && !m.Values.IsNull() && !m.Values.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["values"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Values.IsNull() && !m.Values.IsUnknown() &&
				json.Unmarshal([]byte(m.Values.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Values = types.StringValue(string(b))
			}
		}
	} else {
		m.Values = types.StringNull()
	}
	if keepConfiguredJSON && !m.AllowedPlans.IsNull() && !m.AllowedPlans.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["allowed_plans"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.AllowedPlans.IsNull() && !m.AllowedPlans.IsUnknown() &&
				json.Unmarshal([]byte(m.AllowedPlans.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.AllowedPlans = types.StringValue(string(b))
			}
		}
	} else {
		m.AllowedPlans = types.StringNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else {
		m.CreatedAt = types.StringNull()
	}
	if v, ok := c["updated_at"].(string); ok {
		m.UpdatedAt = types.StringValue(v)
	} else {
		m.UpdatedAt = types.StringNull()
	}
}
