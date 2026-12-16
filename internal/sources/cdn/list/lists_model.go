package list

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// ListsModel is the Terraform model for lists.
type ListsModel struct {
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Namespace    types.String `tfsdk:"namespace"`
	Type         types.String `tfsdk:"type"`
	Scope        types.String `tfsdk:"scope"`
	Values       types.List   `tfsdk:"values"`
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
		v, err := client.ToAPI(m.Values, client.Paths{JSON: []string{"value"}})
		if err != nil {
			return nil, fmt.Errorf("values: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Values = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"value": types.StringType,
		"desc":  types.StringType,
	}}}, m.Values, c["values"], true, client.Paths{JSON: []string{"value"}}).(types.List)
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *ListsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := c["namespace"].(string); ok {
		m.Namespace = types.StringValue(v)
	} else if !keepConfigured || m.Namespace.IsUnknown() {
		m.Namespace = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["scope"].(string); ok {
		m.Scope = types.StringValue(v)
	} else if !keepConfigured || m.Scope.IsUnknown() {
		m.Scope = types.StringNull()
	}
	m.Values = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"value": types.StringType,
		"desc":  types.StringType,
	}}}, m.Values, c["values"], keepConfigured, client.Paths{JSON: []string{"value"}}).(types.List)
	if keepConfigured && !m.AllowedPlans.IsNull() && !m.AllowedPlans.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.AllowedPlans = client.JSONString(m.AllowedPlans, c["allowed_plans"])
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
func (m *ListsModel) keepPlanned(planned *ListsModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Namespace = client.KeepKnown(planned.Namespace, m.Namespace).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Scope = client.KeepKnown(planned.Scope, m.Scope).(types.String)
	m.Values = client.KeepKnown(planned.Values, m.Values).(types.List)
	m.AllowedPlans = client.KeepKnown(planned.AllowedPlans, m.AllowedPlans).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
}
