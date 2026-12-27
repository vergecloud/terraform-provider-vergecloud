package load_balancer

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// LoadBalancersModel is the Terraform model for load_balancers.
type LoadBalancersModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Status      types.Bool   `tfsdk:"status"`
	TimeSlice   types.String `tfsdk:"time_slice"`
	Method      types.String `tfsdk:"method"`
	Id          types.String `tfsdk:"id"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	Domain      types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *LoadBalancersModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueBool()
	}
	if !m.TimeSlice.IsNull() && !m.TimeSlice.IsUnknown() {
		out["time_slice"] = m.TimeSlice.ValueString()
	}
	if !m.Method.IsNull() && !m.Method.IsUnknown() {
		out["method"] = m.Method.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *LoadBalancersModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["time_slice"].(string); ok {
		m.TimeSlice = types.StringValue(v)
	} else if m.TimeSlice.IsUnknown() {
		m.TimeSlice = types.StringNull()
	}
	if v, ok := c["method"].(string); ok {
		m.Method = types.StringValue(v)
	} else if m.Method.IsUnknown() {
		m.Method = types.StringNull()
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
func (m *LoadBalancersModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["time_slice"].(string); ok {
		m.TimeSlice = types.StringValue(v)
	} else if !keepConfigured || m.TimeSlice.IsUnknown() {
		m.TimeSlice = types.StringNull()
	}
	if v, ok := c["method"].(string); ok {
		m.Method = types.StringValue(v)
	} else if !keepConfigured || m.Method.IsUnknown() {
		m.Method = types.StringNull()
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
func (m *LoadBalancersModel) keepPlanned(planned *LoadBalancersModel) {
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.Bool)
	m.TimeSlice = client.KeepKnown(planned.TimeSlice, m.TimeSlice).(types.String)
	m.Method = client.KeepKnown(planned.Method, m.Method).(types.String)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
