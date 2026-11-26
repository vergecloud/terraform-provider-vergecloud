package response_transforms

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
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
		var v json.RawMessage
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
	if v, ok := client.Int64(c["seq"]); ok {
		m.Seq = types.Int64Value(v)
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *ResponseTransformsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := client.Int64(c["seq"]); ok {
		m.Seq = types.Int64Value(v)
	} else if !keepConfigured || m.Seq.IsUnknown() {
		m.Seq = types.Int64Null()
	}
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
	if keepConfigured && !m.Transforms.IsNull() && !m.Transforms.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Transforms = client.JSONString(m.Transforms, c["transforms"])
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else if !keepConfigured || m.CreatedAt.IsUnknown() {
		m.CreatedAt = types.StringNull()
	}
	if v, ok := c["updated_at"].(string); ok {
		m.UpdatedAt = types.StringValue(v)
	} else if !keepConfigured || m.UpdatedAt.IsUnknown() {
		m.UpdatedAt = types.StringNull()
	}
}
