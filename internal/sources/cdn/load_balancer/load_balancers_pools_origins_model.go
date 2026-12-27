package load_balancer

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// LoadBalancersPoolsOriginsModel is the Terraform model for load_balancers_pools_origins.
type LoadBalancersPoolsOriginsModel struct {
	Id                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Status             types.Bool   `tfsdk:"status"`
	Address            types.String `tfsdk:"address"`
	Port               types.Int64  `tfsdk:"port"`
	Weight             types.Int64  `tfsdk:"weight"`
	Protocol           types.String `tfsdk:"protocol"`
	HostHeader         types.String `tfsdk:"host_header"`
	HealthCheckStatus  types.String `tfsdk:"health_check_status"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	Domain             types.String `tfsdk:"domain"`
	LoadBalancerId     types.String `tfsdk:"load_balancer_id"`
	LoadBalancerPoolId types.String `tfsdk:"load_balancer_pool_id"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *LoadBalancersPoolsOriginsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueBool()
	}
	if !m.Address.IsNull() && !m.Address.IsUnknown() {
		out["address"] = m.Address.ValueString()
	}
	if !m.Port.IsNull() && !m.Port.IsUnknown() {
		out["port"] = m.Port.ValueInt64()
	}
	if !m.Weight.IsNull() && !m.Weight.IsUnknown() {
		out["weight"] = m.Weight.ValueInt64()
	}
	if !m.Protocol.IsNull() && !m.Protocol.IsUnknown() {
		out["protocol"] = m.Protocol.ValueString()
	}
	if !m.HostHeader.IsNull() && !m.HostHeader.IsUnknown() {
		out["host_header"] = m.HostHeader.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *LoadBalancersPoolsOriginsModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["address"].(string); ok {
		m.Address = types.StringValue(v)
	} else if m.Address.IsUnknown() {
		m.Address = types.StringNull()
	}
	if v, ok := client.Int64(c["port"]); ok {
		m.Port = types.Int64Value(v)
	} else if m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if v, ok := client.Int64(c["weight"]); ok {
		m.Weight = types.Int64Value(v)
	} else if m.Weight.IsUnknown() {
		m.Weight = types.Int64Null()
	}
	if v, ok := c["protocol"].(string); ok {
		m.Protocol = types.StringValue(v)
	} else if m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}
	if v, ok := c["host_header"].(string); ok {
		m.HostHeader = types.StringValue(v)
	} else if m.HostHeader.IsUnknown() {
		m.HostHeader = types.StringNull()
	}
	if v, ok := c["health_check_status"].(string); ok {
		m.HealthCheckStatus = types.StringValue(v)
	} else if m.HealthCheckStatus.IsUnknown() {
		m.HealthCheckStatus = types.StringNull()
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
func (m *LoadBalancersPoolsOriginsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := c["address"].(string); ok {
		m.Address = types.StringValue(v)
	} else if !keepConfigured || m.Address.IsUnknown() {
		m.Address = types.StringNull()
	}
	if v, ok := client.Int64(c["port"]); ok {
		m.Port = types.Int64Value(v)
	} else if !keepConfigured || m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if v, ok := client.Int64(c["weight"]); ok {
		m.Weight = types.Int64Value(v)
	} else if !keepConfigured || m.Weight.IsUnknown() {
		m.Weight = types.Int64Null()
	}
	if v, ok := c["protocol"].(string); ok {
		m.Protocol = types.StringValue(v)
	} else if !keepConfigured || m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}
	if v, ok := c["host_header"].(string); ok {
		m.HostHeader = types.StringValue(v)
	} else if !keepConfigured || m.HostHeader.IsUnknown() {
		m.HostHeader = types.StringNull()
	}
	if v, ok := c["health_check_status"].(string); ok {
		m.HealthCheckStatus = types.StringValue(v)
	} else if !keepConfigured || m.HealthCheckStatus.IsUnknown() {
		m.HealthCheckStatus = types.StringNull()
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
func (m *LoadBalancersPoolsOriginsModel) keepPlanned(planned *LoadBalancersPoolsOriginsModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.Bool)
	m.Address = client.KeepKnown(planned.Address, m.Address).(types.String)
	m.Port = client.KeepKnown(planned.Port, m.Port).(types.Int64)
	m.Weight = client.KeepKnown(planned.Weight, m.Weight).(types.Int64)
	m.Protocol = client.KeepKnown(planned.Protocol, m.Protocol).(types.String)
	m.HostHeader = client.KeepKnown(planned.HostHeader, m.HostHeader).(types.String)
	m.HealthCheckStatus = client.KeepKnown(planned.HealthCheckStatus, m.HealthCheckStatus).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
	m.LoadBalancerId = client.KeepKnown(planned.LoadBalancerId, m.LoadBalancerId).(types.String)
	m.LoadBalancerPoolId = client.KeepKnown(planned.LoadBalancerPoolId, m.LoadBalancerPoolId).(types.String)
}
