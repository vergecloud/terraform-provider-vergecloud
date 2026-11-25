package load_balancer

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.NextUpstreamTcpCodes.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("next_upstream_tcp_codes: invalid JSON: %w", err)
		}
		out["next_upstream_tcp_codes"] = v
	}
	if !m.Regions.IsNull() && !m.Regions.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Regions.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("regions: invalid JSON: %w", err)
		}
		out["regions"] = v
	}
	if !m.Origins.IsNull() && !m.Origins.IsUnknown() {
		var v interface{}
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
	if v, ok := c["priority"].(float64); ok {
		m.Priority = types.Int64Value(int64(v))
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
func (m *LoadBalancersPoolsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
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
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else {
		m.Status = types.BoolNull()
	}
	if v, ok := c["priority"].(float64); ok {
		m.Priority = types.Int64Value(int64(v))
	} else {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["method"].(string); ok {
		m.Method = types.StringValue(v)
	} else {
		m.Method = types.StringNull()
	}
	if v, ok := c["grpc_status"].(bool); ok {
		m.GrpcStatus = types.BoolValue(v)
	} else {
		m.GrpcStatus = types.BoolNull()
	}
	if v, ok := c["keepalive"].(string); ok {
		m.Keepalive = types.StringValue(v)
	} else {
		m.Keepalive = types.StringNull()
	}
	if v, ok := c["next_upstream_tcp"].(string); ok {
		m.NextUpstreamTcp = types.StringValue(v)
	} else {
		m.NextUpstreamTcp = types.StringNull()
	}
	if keepConfiguredJSON && !m.NextUpstreamTcpCodes.IsNull() && !m.NextUpstreamTcpCodes.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["next_upstream_tcp_codes"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.NextUpstreamTcpCodes.IsNull() && !m.NextUpstreamTcpCodes.IsUnknown() &&
				json.Unmarshal([]byte(m.NextUpstreamTcpCodes.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.NextUpstreamTcpCodes = types.StringValue(string(b))
			}
		}
	} else {
		m.NextUpstreamTcpCodes = types.StringNull()
	}
	if keepConfiguredJSON && !m.Regions.IsNull() && !m.Regions.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["regions"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Regions.IsNull() && !m.Regions.IsUnknown() &&
				json.Unmarshal([]byte(m.Regions.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Regions = types.StringValue(string(b))
			}
		}
	} else {
		m.Regions = types.StringNull()
	}
	if keepConfiguredJSON && !m.Origins.IsNull() && !m.Origins.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["origins"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Origins.IsNull() && !m.Origins.IsUnknown() &&
				json.Unmarshal([]byte(m.Origins.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Origins = types.StringValue(string(b))
			}
		}
	} else {
		m.Origins = types.StringNull()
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
