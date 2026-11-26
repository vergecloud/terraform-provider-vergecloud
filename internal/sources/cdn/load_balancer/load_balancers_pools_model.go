package load_balancer

import (
	"encoding/json"
	"fmt"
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
	NextUpstreamTcpCodes types.String `tfsdk:"next_upstream_tcp_codes"`
	Regions              types.String `tfsdk:"regions"`
	Origins              types.String `tfsdk:"origins"`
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
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.NextUpstreamTcpCodes.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("next_upstream_tcp_codes: invalid JSON: %w", err)
		}
		out["next_upstream_tcp_codes"] = v
	}
	if !m.Regions.IsNull() && !m.Regions.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Regions.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("regions: invalid JSON: %w", err)
		}
		out["regions"] = v
	}
	if !m.Origins.IsNull() && !m.Origins.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Origins.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("origins: invalid JSON: %w", err)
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
	if v, ok := c["next_upstream_tcp_codes"]; ok {
		if m.NextUpstreamTcpCodes.IsNull() || m.NextUpstreamTcpCodes.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.NextUpstreamTcpCodes = types.StringValue(string(b))
			}
		}
	} else if m.NextUpstreamTcpCodes.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.NextUpstreamTcpCodes = types.StringNull()
	}
	if v, ok := c["regions"]; ok {
		if m.Regions.IsNull() || m.Regions.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Regions = types.StringValue(string(b))
			}
		}
	} else if m.Regions.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Regions = types.StringNull()
	}
	if v, ok := c["origins"]; ok {
		if m.Origins.IsNull() || m.Origins.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Origins = types.StringValue(string(b))
			}
		}
	} else if m.Origins.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Origins = types.StringNull()
	}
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
	if keepConfigured && !m.NextUpstreamTcpCodes.IsNull() && !m.NextUpstreamTcpCodes.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.NextUpstreamTcpCodes = client.JSONString(m.NextUpstreamTcpCodes, c["next_upstream_tcp_codes"])
	}
	if keepConfigured && !m.Regions.IsNull() && !m.Regions.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Regions = client.JSONString(m.Regions, c["regions"])
	}
	if keepConfigured && !m.Origins.IsNull() && !m.Origins.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Origins = client.JSONString(m.Origins, c["origins"])
	}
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
