package dns_records

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// DnsRecordsModel is the Terraform model for dns_records.
type DnsRecordsModel struct {
	Id                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Ttl                    types.Int64  `tfsdk:"ttl"`
	Cloud                  types.Bool   `tfsdk:"cloud"`
	UpstreamHttps          types.String `tfsdk:"upstream_https"`
	IpFilterMode           types.Object `tfsdk:"ip_filter_mode"`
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
		v, err := client.ToAPI(m.IpFilterMode, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("ip_filter_mode: %w", err)
		}
		out["ip_filter_mode"] = v
	}
	if !m.Value.IsNull() && !m.Value.IsUnknown() {
		var v json.RawMessage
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
	if v, ok := client.Int64(c["ttl"]); ok {
		m.Ttl = types.Int64Value(v)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.IpFilterMode = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"count":      types.StringType,
		"order":      types.StringType,
		"geo_filter": types.StringType,
	}}, m.IpFilterMode, c["ip_filter_mode"], true, client.Paths{}).(types.Object)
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *DnsRecordsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := client.Int64(c["ttl"]); ok {
		m.Ttl = types.Int64Value(v)
	} else if !keepConfigured || m.Ttl.IsUnknown() {
		m.Ttl = types.Int64Null()
	}
	if v, ok := c["cloud"].(bool); ok {
		m.Cloud = types.BoolValue(v)
	} else if !keepConfigured || m.Cloud.IsUnknown() {
		m.Cloud = types.BoolNull()
	}
	if v, ok := c["upstream_https"].(string); ok {
		m.UpstreamHttps = types.StringValue(v)
	} else if !keepConfigured || m.UpstreamHttps.IsUnknown() {
		m.UpstreamHttps = types.StringNull()
	}
	m.IpFilterMode = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"count":      types.StringType,
		"order":      types.StringType,
		"geo_filter": types.StringType,
	}}, m.IpFilterMode, c["ip_filter_mode"], keepConfigured, client.Paths{}).(types.Object)
	if v, ok := c["is_protected"].(bool); ok {
		m.IsProtected = types.BoolValue(v)
	} else if !keepConfigured || m.IsProtected.IsUnknown() {
		m.IsProtected = types.BoolNull()
	}
	if keepConfigured && !m.Usage.IsNull() && !m.Usage.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Usage = client.JSONString(m.Usage, c["usage"])
	}
	if v, ok := c["advanced_load_balancer_id"].(string); ok {
		m.AdvancedLoadBalancerId = types.StringValue(v)
	} else if !keepConfigured || m.AdvancedLoadBalancerId.IsUnknown() {
		m.AdvancedLoadBalancerId = types.StringNull()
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
	if keepConfigured && !m.Value.IsNull() && !m.Value.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Value = client.JSONString(m.Value, c["value"])
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *DnsRecordsModel) keepPlanned(planned *DnsRecordsModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Ttl = client.KeepKnown(planned.Ttl, m.Ttl).(types.Int64)
	m.Cloud = client.KeepKnown(planned.Cloud, m.Cloud).(types.Bool)
	m.UpstreamHttps = client.KeepKnown(planned.UpstreamHttps, m.UpstreamHttps).(types.String)
	m.IpFilterMode = client.KeepKnown(planned.IpFilterMode, m.IpFilterMode).(types.Object)
	m.IsProtected = client.KeepKnown(planned.IsProtected, m.IsProtected).(types.Bool)
	m.Usage = client.KeepKnown(planned.Usage, m.Usage).(types.String)
	m.AdvancedLoadBalancerId = client.KeepKnown(planned.AdvancedLoadBalancerId, m.AdvancedLoadBalancerId).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Value = client.KeepKnown(planned.Value, m.Value).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
