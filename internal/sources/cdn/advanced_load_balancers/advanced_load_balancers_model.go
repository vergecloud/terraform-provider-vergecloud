package advanced_load_balancers

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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
	Records        types.List   `tfsdk:"records"`
	Pools          types.List   `tfsdk:"pools"`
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
		v, err := client.ToAPI(m.Records, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("records: %w", err)
		}
		out["records"] = v
	}
	if !m.Pools.IsNull() && !m.Pools.IsUnknown() {
		v, err := client.ToAPI(m.Pools, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("pools: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Records = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":   types.StringType,
		"name": types.StringType,
		"ttl":  types.Int64Type,
	}}}, m.Records, c["records"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Pools = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":          types.StringType,
		"name":        types.StringType,
		"description": types.StringType,
		"priority":    types.Int64Type,
		"weight":      types.Int64Type,
		"threshold":   types.Int64Type,
		"is_fallback": types.BoolType,
		"origins": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
			"id":                types.StringType,
			"address":           types.StringType,
			"port":              types.Int64Type,
			"configured_weight": types.Int64Type,
		}}},
	}}}, m.Pools, c["pools"], true, client.Paths{}).(types.List)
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
	m.Records = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":   types.StringType,
		"name": types.StringType,
		"ttl":  types.Int64Type,
	}}}, m.Records, c["records"], keepConfigured, client.Paths{}).(types.List)
	m.Pools = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":          types.StringType,
		"name":        types.StringType,
		"description": types.StringType,
		"priority":    types.Int64Type,
		"weight":      types.Int64Type,
		"threshold":   types.Int64Type,
		"is_fallback": types.BoolType,
		"origins": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
			"id":                types.StringType,
			"address":           types.StringType,
			"port":              types.Int64Type,
			"configured_weight": types.Int64Type,
		}}},
	}}}, m.Pools, c["pools"], keepConfigured, client.Paths{}).(types.List)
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

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *AdvancedLoadBalancersModel) keepPlanned(planned *AdvancedLoadBalancersModel) {
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.SteeringMode = client.KeepKnown(planned.SteeringMode, m.SteeringMode).(types.String)
	m.AnswerMode = client.KeepKnown(planned.AnswerMode, m.AnswerMode).(types.String)
	m.RecordType = client.KeepKnown(planned.RecordType, m.RecordType).(types.String)
	m.Records = client.KeepKnown(planned.Records, m.Records).(types.List)
	m.Pools = client.KeepKnown(planned.Pools, m.Pools).(types.List)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.FallbackPoolId = client.KeepKnown(planned.FallbackPoolId, m.FallbackPoolId).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
