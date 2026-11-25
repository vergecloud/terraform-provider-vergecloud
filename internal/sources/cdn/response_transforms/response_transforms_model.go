package response_transforms

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ResponseTransformsModel is the Terraform model for response_transforms.
type ResponseTransformsModel struct {
	Seq         types.Int64  `tfsdk:"seq"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Transforms  types.String `tfsdk:"transforms"`
	Id          types.String `tfsdk:"id"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	Domain      types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *ResponseTransformsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Seq.IsNull() && !m.Seq.IsUnknown() {
		out["seq"] = m.Seq.ValueInt64()
	}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Transforms.IsNull() && !m.Transforms.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Transforms.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("transforms: invalid JSON: %w", err)
		}
		out["transforms"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *ResponseTransformsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["seq"].(float64); ok {
		m.Seq = types.Int64Value(int64(v))
	} else if m.Seq.IsUnknown() {
		m.Seq = types.Int64Null()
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
	if v, ok := c["transforms"]; ok {
		if m.Transforms.IsNull() || m.Transforms.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Transforms = types.StringValue(string(b))
			}
		}
	} else if m.Transforms.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Transforms = types.StringNull()
	}
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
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
func (m *ResponseTransformsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["seq"].(float64); ok {
		m.Seq = types.Int64Value(int64(v))
	} else {
		m.Seq = types.Int64Null()
	}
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
	if keepConfiguredJSON && !m.Transforms.IsNull() && !m.Transforms.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["transforms"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Transforms.IsNull() && !m.Transforms.IsUnknown() &&
				json.Unmarshal([]byte(m.Transforms.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Transforms = types.StringValue(string(b))
			}
		}
	} else {
		m.Transforms = types.StringNull()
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
