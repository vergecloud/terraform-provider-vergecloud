package advanced_load_balancers

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// AdvancedLoadBalancersModel is the Terraform model for advanced_load_balancers.
type AdvancedLoadBalancersModel struct {
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	SteeringMode   types.String `tfsdk:"steering_mode"`
	AnswerMode     types.String `tfsdk:"answer_mode"`
	RecordType     types.String `tfsdk:"record_type"`
	Records        types.String `tfsdk:"records"`
	Pools          types.String `tfsdk:"pools"`
	Id             types.String `tfsdk:"id"`
	FallbackPoolId types.String `tfsdk:"fallback_pool_id"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
	Domain         types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *AdvancedLoadBalancersModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.SteeringMode.IsNull() && !m.SteeringMode.IsUnknown() {
		out["steering_mode"] = m.SteeringMode.ValueString()
	}
	if !m.AnswerMode.IsNull() && !m.AnswerMode.IsUnknown() {
		out["answer_mode"] = m.AnswerMode.ValueString()
	}
	if !m.RecordType.IsNull() && !m.RecordType.IsUnknown() {
		out["record_type"] = m.RecordType.ValueString()
	}
	if !m.Records.IsNull() && !m.Records.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Records.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("records: invalid JSON: %w", err)
		}
		out["records"] = v
	}
	if !m.Pools.IsNull() && !m.Pools.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Pools.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("pools: invalid JSON: %w", err)
		}
		out["pools"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *AdvancedLoadBalancersModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["steering_mode"].(string); ok {
		m.SteeringMode = types.StringValue(v)
	} else if m.SteeringMode.IsUnknown() {
		m.SteeringMode = types.StringNull()
	}
	if v, ok := c["answer_mode"].(string); ok {
		m.AnswerMode = types.StringValue(v)
	} else if m.AnswerMode.IsUnknown() {
		m.AnswerMode = types.StringNull()
	}
	if v, ok := c["record_type"].(string); ok {
		m.RecordType = types.StringValue(v)
	} else if m.RecordType.IsUnknown() {
		m.RecordType = types.StringNull()
	}
	if v, ok := c["records"]; ok {
		if m.Records.IsNull() || m.Records.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Records = types.StringValue(string(b))
			}
		}
	} else if m.Records.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Records = types.StringNull()
	}
	if v, ok := c["pools"]; ok {
		if m.Pools.IsNull() || m.Pools.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Pools = types.StringValue(string(b))
			}
		}
	} else if m.Pools.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Pools = types.StringNull()
	}
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["fallback_pool_id"].(string); ok {
		m.FallbackPoolId = types.StringValue(v)
	} else if m.FallbackPoolId.IsUnknown() {
		m.FallbackPoolId = types.StringNull()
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
func (m *AdvancedLoadBalancersModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := c["steering_mode"].(string); ok {
		m.SteeringMode = types.StringValue(v)
	} else if !keepConfigured || m.SteeringMode.IsUnknown() {
		m.SteeringMode = types.StringNull()
	}
	if v, ok := c["answer_mode"].(string); ok {
		m.AnswerMode = types.StringValue(v)
	} else if !keepConfigured || m.AnswerMode.IsUnknown() {
		m.AnswerMode = types.StringNull()
	}
	if v, ok := c["record_type"].(string); ok {
		m.RecordType = types.StringValue(v)
	} else if !keepConfigured || m.RecordType.IsUnknown() {
		m.RecordType = types.StringNull()
	}
	if keepConfigured && !m.Records.IsNull() && !m.Records.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Records = client.JSONString(m.Records, c["records"])
	}
	if keepConfigured && !m.Pools.IsNull() && !m.Pools.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Pools = client.JSONString(m.Pools, c["pools"])
	}
	if v, ok := c["fallback_pool_id"].(string); ok {
		m.FallbackPoolId = types.StringValue(v)
	} else if !keepConfigured || m.FallbackPoolId.IsUnknown() {
		m.FallbackPoolId = types.StringNull()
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
