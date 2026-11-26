package active_health_check

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// ActiveHealthCheckModel is the Terraform model for active_health_check.
type ActiveHealthCheckModel struct {
	Id                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	Origin              types.String `tfsdk:"origin"`
	OriginType          types.String `tfsdk:"origin_type"`
	Upstreams           types.String `tfsdk:"upstreams"`
	Interval            types.Int64  `tfsdk:"interval"`
	Threshold           types.Int64  `tfsdk:"threshold"`
	Type                types.String `tfsdk:"type"`
	Status              types.Bool   `tfsdk:"status"`
	Retries             types.Int64  `tfsdk:"retries"`
	Zones               types.String `tfsdk:"zones"`
	MonitoringUpdatedAt types.String `tfsdk:"monitoring_updated_at"`
	RequestConfig       types.String `tfsdk:"request_config"`
	Domain              types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *ActiveHealthCheckModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Origin.IsNull() && !m.Origin.IsUnknown() {
		out["origin"] = m.Origin.ValueString()
	}
	if !m.OriginType.IsNull() && !m.OriginType.IsUnknown() {
		out["origin_type"] = m.OriginType.ValueString()
	}
	if !m.Upstreams.IsNull() && !m.Upstreams.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Upstreams.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("upstreams: invalid JSON: %w", err)
		}
		out["upstreams"] = v
	}
	if !m.Interval.IsNull() && !m.Interval.IsUnknown() {
		out["interval"] = m.Interval.ValueInt64()
	}
	if !m.Threshold.IsNull() && !m.Threshold.IsUnknown() {
		out["threshold"] = m.Threshold.ValueInt64()
	}
	if !m.Type.IsNull() && !m.Type.IsUnknown() {
		out["type"] = m.Type.ValueString()
	}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueBool()
	}
	if !m.Retries.IsNull() && !m.Retries.IsUnknown() {
		out["retries"] = m.Retries.ValueInt64()
	}
	if !m.Zones.IsNull() && !m.Zones.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Zones.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("zones: invalid JSON: %w", err)
		}
		out["zones"] = v
	}
	if !m.MonitoringUpdatedAt.IsNull() && !m.MonitoringUpdatedAt.IsUnknown() {
		out["monitoring_updated_at"] = m.MonitoringUpdatedAt.ValueString()
	}
	if !m.RequestConfig.IsNull() && !m.RequestConfig.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.RequestConfig.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("request_config: invalid JSON: %w", err)
		}
		out["request_config"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *ActiveHealthCheckModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["origin"].(string); ok {
		m.Origin = types.StringValue(v)
	} else if m.Origin.IsUnknown() {
		m.Origin = types.StringNull()
	}
	if v, ok := c["origin_type"].(string); ok {
		m.OriginType = types.StringValue(v)
	} else if m.OriginType.IsUnknown() {
		m.OriginType = types.StringNull()
	}
	if v, ok := c["upstreams"]; ok {
		if m.Upstreams.IsNull() || m.Upstreams.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Upstreams = types.StringValue(string(b))
			}
		}
	} else if m.Upstreams.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Upstreams = types.StringNull()
	}
	if v, ok := client.Int64(c["interval"]); ok {
		m.Interval = types.Int64Value(v)
	} else if m.Interval.IsUnknown() {
		m.Interval = types.Int64Null()
	}
	if v, ok := client.Int64(c["threshold"]); ok {
		m.Threshold = types.Int64Value(v)
	} else if m.Threshold.IsUnknown() {
		m.Threshold = types.Int64Null()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := client.Int64(c["retries"]); ok {
		m.Retries = types.Int64Value(v)
	} else if m.Retries.IsUnknown() {
		m.Retries = types.Int64Null()
	}
	if v, ok := c["zones"]; ok {
		if m.Zones.IsNull() || m.Zones.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Zones = types.StringValue(string(b))
			}
		}
	} else if m.Zones.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Zones = types.StringNull()
	}
	if v, ok := c["monitoring_updated_at"].(string); ok {
		m.MonitoringUpdatedAt = types.StringValue(v)
	} else if m.MonitoringUpdatedAt.IsUnknown() {
		m.MonitoringUpdatedAt = types.StringNull()
	}
	if v, ok := c["request_config"]; ok {
		if m.RequestConfig.IsNull() || m.RequestConfig.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.RequestConfig = types.StringValue(string(b))
			}
		}
	} else if m.RequestConfig.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.RequestConfig = types.StringNull()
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
func (m *ActiveHealthCheckModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := c["origin"].(string); ok {
		m.Origin = types.StringValue(v)
	} else if !keepConfigured || m.Origin.IsUnknown() {
		m.Origin = types.StringNull()
	}
	if v, ok := c["origin_type"].(string); ok {
		m.OriginType = types.StringValue(v)
	} else if !keepConfigured || m.OriginType.IsUnknown() {
		m.OriginType = types.StringNull()
	}
	if keepConfigured && !m.Upstreams.IsNull() && !m.Upstreams.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Upstreams = client.JSONString(m.Upstreams, c["upstreams"])
	}
	if v, ok := client.Int64(c["interval"]); ok {
		m.Interval = types.Int64Value(v)
	} else if !keepConfigured || m.Interval.IsUnknown() {
		m.Interval = types.Int64Null()
	}
	if v, ok := client.Int64(c["threshold"]); ok {
		m.Threshold = types.Int64Value(v)
	} else if !keepConfigured || m.Threshold.IsUnknown() {
		m.Threshold = types.Int64Null()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.BoolNull()
	}
	if v, ok := client.Int64(c["retries"]); ok {
		m.Retries = types.Int64Value(v)
	} else if !keepConfigured || m.Retries.IsUnknown() {
		m.Retries = types.Int64Null()
	}
	if keepConfigured && !m.Zones.IsNull() && !m.Zones.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Zones = client.JSONString(m.Zones, c["zones"])
	}
	if v, ok := c["monitoring_updated_at"].(string); ok {
		m.MonitoringUpdatedAt = types.StringValue(v)
	} else if !keepConfigured || m.MonitoringUpdatedAt.IsUnknown() {
		m.MonitoringUpdatedAt = types.StringNull()
	}
	if keepConfigured && !m.RequestConfig.IsNull() && !m.RequestConfig.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.RequestConfig = client.JSONString(m.RequestConfig, c["request_config"])
	}
}
