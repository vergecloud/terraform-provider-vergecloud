package active_health_check

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
		var v interface{}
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.Zones.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("zones: invalid JSON: %w", err)
		}
		out["zones"] = v
	}
	if !m.MonitoringUpdatedAt.IsNull() && !m.MonitoringUpdatedAt.IsUnknown() {
		out["monitoring_updated_at"] = m.MonitoringUpdatedAt.ValueString()
	}
	if !m.RequestConfig.IsNull() && !m.RequestConfig.IsUnknown() {
		var v interface{}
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
	if v, ok := c["interval"].(float64); ok {
		m.Interval = types.Int64Value(int64(v))
	} else if m.Interval.IsUnknown() {
		m.Interval = types.Int64Null()
	}
	if v, ok := c["threshold"].(float64); ok {
		m.Threshold = types.Int64Value(int64(v))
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
	if v, ok := c["retries"].(float64); ok {
		m.Retries = types.Int64Value(int64(v))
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
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *ActiveHealthCheckModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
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
	if v, ok := c["origin"].(string); ok {
		m.Origin = types.StringValue(v)
	} else {
		m.Origin = types.StringNull()
	}
	if v, ok := c["origin_type"].(string); ok {
		m.OriginType = types.StringValue(v)
	} else {
		m.OriginType = types.StringNull()
	}
	if keepConfiguredJSON && !m.Upstreams.IsNull() && !m.Upstreams.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["upstreams"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Upstreams.IsNull() && !m.Upstreams.IsUnknown() &&
				json.Unmarshal([]byte(m.Upstreams.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Upstreams = types.StringValue(string(b))
			}
		}
	} else {
		m.Upstreams = types.StringNull()
	}
	if v, ok := c["interval"].(float64); ok {
		m.Interval = types.Int64Value(int64(v))
	} else {
		m.Interval = types.Int64Null()
	}
	if v, ok := c["threshold"].(float64); ok {
		m.Threshold = types.Int64Value(int64(v))
	} else {
		m.Threshold = types.Int64Null()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else {
		m.Type = types.StringNull()
	}
	if v, ok := c["status"].(bool); ok {
		m.Status = types.BoolValue(v)
	} else {
		m.Status = types.BoolNull()
	}
	if v, ok := c["retries"].(float64); ok {
		m.Retries = types.Int64Value(int64(v))
	} else {
		m.Retries = types.Int64Null()
	}
	if keepConfiguredJSON && !m.Zones.IsNull() && !m.Zones.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["zones"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Zones.IsNull() && !m.Zones.IsUnknown() &&
				json.Unmarshal([]byte(m.Zones.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Zones = types.StringValue(string(b))
			}
		}
	} else {
		m.Zones = types.StringNull()
	}
	if v, ok := c["monitoring_updated_at"].(string); ok {
		m.MonitoringUpdatedAt = types.StringValue(v)
	} else {
		m.MonitoringUpdatedAt = types.StringNull()
	}
	if keepConfiguredJSON && !m.RequestConfig.IsNull() && !m.RequestConfig.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["request_config"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.RequestConfig.IsNull() && !m.RequestConfig.IsUnknown() &&
				json.Unmarshal([]byte(m.RequestConfig.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.RequestConfig = types.StringValue(string(b))
			}
		}
	} else {
		m.RequestConfig = types.StringNull()
	}
}
