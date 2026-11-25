package load_balancer

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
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
	if v, ok := c["port"].(float64); ok {
		m.Port = types.Int64Value(int64(v))
	} else if m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if v, ok := c["weight"].(float64); ok {
		m.Weight = types.Int64Value(int64(v))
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
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *LoadBalancersPoolsOriginsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else {
		m.Status = types.BoolNull()
	}
	if v, ok := c["address"].(string); ok {
		m.Address = types.StringValue(v)
	} else {
		m.Address = types.StringNull()
	}
	if v, ok := c["port"].(float64); ok {
		m.Port = types.Int64Value(int64(v))
	} else {
		m.Port = types.Int64Null()
	}
	if v, ok := c["weight"].(float64); ok {
		m.Weight = types.Int64Value(int64(v))
	} else {
		m.Weight = types.Int64Null()
	}
	if v, ok := c["protocol"].(string); ok {
		m.Protocol = types.StringValue(v)
	} else {
		m.Protocol = types.StringNull()
	}
	if v, ok := c["host_header"].(string); ok {
		m.HostHeader = types.StringValue(v)
	} else {
		m.HostHeader = types.StringNull()
	}
	if v, ok := c["health_check_status"].(string); ok {
		m.HealthCheckStatus = types.StringValue(v)
	} else {
		m.HealthCheckStatus = types.StringNull()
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
