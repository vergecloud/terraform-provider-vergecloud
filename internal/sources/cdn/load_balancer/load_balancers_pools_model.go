package load_balancer

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// LoadBalancersPoolsModel is the Terraform model for load_balancers_pools.
type LoadBalancersPoolsModel struct {
	Id                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Status               types.Bool   `tfsdk:"status"`
	Priority             types.Int64  `tfsdk:"priority"`
	Method               types.String `tfsdk:"method"`
	GrpcStatus           types.Bool   `tfsdk:"grpc_status"`
	Keepalive            types.String `tfsdk:"keepalive"`
	NextUpstreamTcp      types.String `tfsdk:"next_upstream_tcp"`
	NextUpstreamTcpCodes types.Object `tfsdk:"next_upstream_tcp_codes"`
	Regions              types.List   `tfsdk:"regions"`
	Origins              types.List   `tfsdk:"origins"`
	MonitoringStatus     types.String `tfsdk:"monitoring_status"`
	CreatedAt            types.String `tfsdk:"created_at"`
	UpdatedAt            types.String `tfsdk:"updated_at"`
	Domain               types.String `tfsdk:"domain"`
	LoadBalancerId       types.String `tfsdk:"load_balancer_id"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *LoadBalancersPoolsModel) ToBody() (map[string]interface{}, error) {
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
	if !m.Priority.IsNull() && !m.Priority.IsUnknown() {
		out["priority"] = m.Priority.ValueInt64()
	}
	if !m.Method.IsNull() && !m.Method.IsUnknown() {
		out["method"] = m.Method.ValueString()
	}
	if !m.GrpcStatus.IsNull() && !m.GrpcStatus.IsUnknown() {
		out["grpc_status"] = m.GrpcStatus.ValueBool()
	}
	if !m.Keepalive.IsNull() && !m.Keepalive.IsUnknown() {
		out["keepalive"] = m.Keepalive.ValueString()
	}
	if !m.NextUpstreamTcp.IsNull() && !m.NextUpstreamTcp.IsUnknown() {
		out["next_upstream_tcp"] = m.NextUpstreamTcp.ValueString()
	}
	if !m.NextUpstreamTcpCodes.IsNull() && !m.NextUpstreamTcpCodes.IsUnknown() {
		v, err := client.ToAPI(m.NextUpstreamTcpCodes, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("next_upstream_tcp_codes: %w", err)
		}
		out["next_upstream_tcp_codes"] = v
	}
	if !m.Regions.IsNull() && !m.Regions.IsUnknown() {
		v, err := client.ToAPI(m.Regions, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("regions: %w", err)
		}
		out["regions"] = v
	}
	if !m.Origins.IsNull() && !m.Origins.IsUnknown() {
		v, err := client.ToAPI(m.Origins, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("origins: %w", err)
		}
		out["origins"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *LoadBalancersPoolsModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := client.Int64(c["priority"]); ok {
		m.Priority = types.Int64Value(v)
	} else if m.Priority.IsUnknown() {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["method"].(string); ok {
		m.Method = types.StringValue(v)
	} else if m.Method.IsUnknown() {
		m.Method = types.StringNull()
	}
	if v, ok := c["grpc_status"].(bool); ok {
		m.GrpcStatus = types.BoolValue(v)
	} else if m.GrpcStatus.IsUnknown() {
		m.GrpcStatus = types.BoolNull()
	}
	if v, ok := c["keepalive"].(string); ok {
		m.Keepalive = types.StringValue(v)
	} else if m.Keepalive.IsUnknown() {
		m.Keepalive = types.StringNull()
	}
	if v, ok := c["next_upstream_tcp"].(string); ok {
		m.NextUpstreamTcp = types.StringValue(v)
	} else if m.NextUpstreamTcp.IsUnknown() {
		m.NextUpstreamTcp = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.NextUpstreamTcpCodes = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"head":    types.ListType{ElemType: types.Int64Type},
		"get":     types.ListType{ElemType: types.Int64Type},
		"post":    types.ListType{ElemType: types.Int64Type},
		"put":     types.ListType{ElemType: types.Int64Type},
		"delete":  types.ListType{ElemType: types.Int64Type},
		"options": types.ListType{ElemType: types.Int64Type},
		"patch":   types.ListType{ElemType: types.Int64Type},
	}}, m.NextUpstreamTcpCodes, c["next_upstream_tcp_codes"], true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Regions = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Regions, c["regions"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Origins = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":          types.StringType,
		"name":        types.StringType,
		"status":      types.BoolType,
		"address":     types.StringType,
		"port":        types.Int64Type,
		"weight":      types.Int64Type,
		"protocol":    types.StringType,
		"host_header": types.StringType,
	}}}, m.Origins, c["origins"], true, client.Paths{}).(types.List)
	if v, ok := c["monitoring_status"].(string); ok {
		m.MonitoringStatus = types.StringValue(v)
	} else if m.MonitoringStatus.IsUnknown() {
		m.MonitoringStatus = types.StringNull()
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
func (m *LoadBalancersPoolsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := client.Int64(c["priority"]); ok {
		m.Priority = types.Int64Value(v)
	} else if !keepConfigured || m.Priority.IsUnknown() {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["method"].(string); ok {
		m.Method = types.StringValue(v)
	} else if !keepConfigured || m.Method.IsUnknown() {
		m.Method = types.StringNull()
	}
	if v, ok := c["grpc_status"].(bool); ok {
		m.GrpcStatus = types.BoolValue(v)
	} else if !keepConfigured || m.GrpcStatus.IsUnknown() {
		m.GrpcStatus = types.BoolNull()
	}
	if v, ok := c["keepalive"].(string); ok {
		m.Keepalive = types.StringValue(v)
	} else if !keepConfigured || m.Keepalive.IsUnknown() {
		m.Keepalive = types.StringNull()
	}
	if v, ok := c["next_upstream_tcp"].(string); ok {
		m.NextUpstreamTcp = types.StringValue(v)
	} else if !keepConfigured || m.NextUpstreamTcp.IsUnknown() {
		m.NextUpstreamTcp = types.StringNull()
	}
	m.NextUpstreamTcpCodes = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"head":    types.ListType{ElemType: types.Int64Type},
		"get":     types.ListType{ElemType: types.Int64Type},
		"post":    types.ListType{ElemType: types.Int64Type},
		"put":     types.ListType{ElemType: types.Int64Type},
		"delete":  types.ListType{ElemType: types.Int64Type},
		"options": types.ListType{ElemType: types.Int64Type},
		"patch":   types.ListType{ElemType: types.Int64Type},
	}}, m.NextUpstreamTcpCodes, c["next_upstream_tcp_codes"], keepConfigured, client.Paths{}).(types.Object)
	m.Regions = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Regions, c["regions"], keepConfigured, client.Paths{}).(types.List)
	m.Origins = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":          types.StringType,
		"name":        types.StringType,
		"status":      types.BoolType,
		"address":     types.StringType,
		"port":        types.Int64Type,
		"weight":      types.Int64Type,
		"protocol":    types.StringType,
		"host_header": types.StringType,
	}}}, m.Origins, c["origins"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := c["monitoring_status"].(string); ok {
		m.MonitoringStatus = types.StringValue(v)
	} else if !keepConfigured || m.MonitoringStatus.IsUnknown() {
		m.MonitoringStatus = types.StringNull()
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
func (m *LoadBalancersPoolsModel) keepPlanned(planned *LoadBalancersPoolsModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.Bool)
	m.Priority = client.KeepKnown(planned.Priority, m.Priority).(types.Int64)
	m.Method = client.KeepKnown(planned.Method, m.Method).(types.String)
	m.GrpcStatus = client.KeepKnown(planned.GrpcStatus, m.GrpcStatus).(types.Bool)
	m.Keepalive = client.KeepKnown(planned.Keepalive, m.Keepalive).(types.String)
	m.NextUpstreamTcp = client.KeepKnown(planned.NextUpstreamTcp, m.NextUpstreamTcp).(types.String)
	m.NextUpstreamTcpCodes = client.KeepKnown(planned.NextUpstreamTcpCodes, m.NextUpstreamTcpCodes).(types.Object)
	m.Regions = client.KeepKnown(planned.Regions, m.Regions).(types.List)
	m.Origins = client.KeepKnown(planned.Origins, m.Origins).(types.List)
	m.MonitoringStatus = client.KeepKnown(planned.MonitoringStatus, m.MonitoringStatus).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
	m.LoadBalancerId = client.KeepKnown(planned.LoadBalancerId, m.LoadBalancerId).(types.String)
}
