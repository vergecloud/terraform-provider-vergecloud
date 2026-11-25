package dns_records

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DnsRecordsModel is the Terraform model for dns_records.
type DnsRecordsModel struct {
	Id                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Ttl                    types.Int64  `tfsdk:"ttl"`
	Cloud                  types.Bool   `tfsdk:"cloud"`
	UpstreamHttps          types.String `tfsdk:"upstream_https"`
	IpFilterMode           types.String `tfsdk:"ip_filter_mode"`
	IsProtected            types.Bool   `tfsdk:"is_protected"`
	Usage                  types.String `tfsdk:"usage"`
	AdvancedLoadBalancerId types.String `tfsdk:"advanced_load_balancer_id"`
	CreatedAt              types.String `tfsdk:"created_at"`
	UpdatedAt              types.String `tfsdk:"updated_at"`
	Value                  types.String `tfsdk:"value"`
	Type                   types.String `tfsdk:"type"`
	Domain                 types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *DnsRecordsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.Ttl.IsNull() && !m.Ttl.IsUnknown() {
		out["ttl"] = m.Ttl.ValueInt64()
	}
	if !m.Cloud.IsNull() && !m.Cloud.IsUnknown() {
		out["cloud"] = m.Cloud.ValueBool()
	}
	if !m.UpstreamHttps.IsNull() && !m.UpstreamHttps.IsUnknown() {
		out["upstream_https"] = m.UpstreamHttps.ValueString()
	}
	if !m.IpFilterMode.IsNull() && !m.IpFilterMode.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.IpFilterMode.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("ip_filter_mode: invalid JSON: %w", err)
		}
		out["ip_filter_mode"] = v
	}
	if !m.Value.IsNull() && !m.Value.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Value.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("value: invalid JSON: %w", err)
		}
		out["value"] = v
	}
	if !m.Type.IsNull() && !m.Type.IsUnknown() {
		out["type"] = m.Type.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *DnsRecordsModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["ttl"].(float64); ok {
		m.Ttl = types.Int64Value(int64(v))
	} else if m.Ttl.IsUnknown() {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["cloud"].(bool); ok {
		m.Cloud = types.BoolValue(v)
	} else if m.Cloud.IsUnknown() {
		m.Cloud = types.BoolNull()
	}
	if v, ok := c["upstream_https"].(string); ok {
		m.UpstreamHttps = types.StringValue(v)
	} else if m.UpstreamHttps.IsUnknown() {
		m.UpstreamHttps = types.StringNull()
	}
	if v, ok := c["ip_filter_mode"]; ok {
		if m.IpFilterMode.IsNull() || m.IpFilterMode.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.IpFilterMode = types.StringValue(string(b))
			}
		}
	} else if m.IpFilterMode.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.IpFilterMode = types.StringNull()
	}
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else if m.IsProtected.IsUnknown() {
		m.IsProtected = types.BoolNull()
	}
	if v, ok := c["usage"]; ok {
		if m.Usage.IsNull() || m.Usage.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Usage = types.StringValue(string(b))
			}
		}
	} else if m.Usage.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Usage = types.StringNull()
	}
	if v, ok := c["advanced_load_balancer_id"].(string); ok {
		m.AdvancedLoadBalancerId = types.StringValue(v)
	} else if m.AdvancedLoadBalancerId.IsUnknown() {
		m.AdvancedLoadBalancerId = types.StringNull()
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
	if v, ok := c["value"]; ok {
		if m.Value.IsNull() || m.Value.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Value = types.StringValue(string(b))
			}
		}
	} else if m.Value.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Value = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *DnsRecordsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := c["ttl"].(float64); ok {
		m.Ttl = types.Int64Value(int64(v))
	} else {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["cloud"].(bool); ok {
		m.Cloud = types.BoolValue(v)
	} else {
		m.Cloud = types.BoolNull()
	}
	if v, ok := c["upstream_https"].(string); ok {
		m.UpstreamHttps = types.StringValue(v)
	} else {
		m.UpstreamHttps = types.StringNull()
	}
	if keepConfiguredJSON && !m.IpFilterMode.IsNull() && !m.IpFilterMode.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["ip_filter_mode"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.IpFilterMode.IsNull() && !m.IpFilterMode.IsUnknown() &&
				json.Unmarshal([]byte(m.IpFilterMode.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.IpFilterMode = types.StringValue(string(b))
			}
		}
	} else {
		m.IpFilterMode = types.StringNull()
	}
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else {
		m.IsProtected = types.BoolNull()
	}
	if keepConfiguredJSON && !m.Usage.IsNull() && !m.Usage.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["usage"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Usage.IsNull() && !m.Usage.IsUnknown() &&
				json.Unmarshal([]byte(m.Usage.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Usage = types.StringValue(string(b))
			}
		}
	} else {
		m.Usage = types.StringNull()
	}
	if v, ok := c["advanced_load_balancer_id"].(string); ok {
		m.AdvancedLoadBalancerId = types.StringValue(v)
	} else {
		m.AdvancedLoadBalancerId = types.StringNull()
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
	if keepConfiguredJSON && !m.Value.IsNull() && !m.Value.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["value"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Value.IsNull() && !m.Value.IsUnknown() &&
				json.Unmarshal([]byte(m.Value.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Value = types.StringValue(string(b))
			}
		}
	} else {
		m.Value = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else {
		m.Type = types.StringNull()
	}
}
