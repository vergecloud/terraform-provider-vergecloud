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
	A                      types.List   `tfsdk:"a"`
	Aaaa                   types.List   `tfsdk:"aaaa"`
	Aname                  types.Object `tfsdk:"aname"`
	Caa                    types.Object `tfsdk:"caa"`
	Cname                  types.Object `tfsdk:"cname"`
	Dkim                   types.Object `tfsdk:"dkim"`
	Mx                     types.Object `tfsdk:"mx"`
	Ns                     types.Object `tfsdk:"ns"`
	Ptr                    types.Object `tfsdk:"ptr"`
	Spf                    types.Object `tfsdk:"spf"`
	Srv                    types.Object `tfsdk:"srv"`
	Tlsa                   types.Object `tfsdk:"tlsa"`
	Txt                    types.Object `tfsdk:"txt"`
	Type                   types.String `tfsdk:"type"`
	Domain                 types.String `tfsdk:"domain"`
}

// DnsRecordsVariants maps each `type` to the attribute holding its `value`.
var DnsRecordsVariants = map[string]string{"a": "a", "aaaa": "aaaa", "aname": "aname", "caa": "caa", "cname": "cname", "dkim": "dkim", "mx": "mx", "ns": "ns", "ptr": "ptr", "spf": "spf", "srv": "srv", "tlsa": "tlsa", "txt": "txt"}

// DnsRecordsVariantPaths holds the JSON/writeOnly child paths of each `type`'s value.
var DnsRecordsVariantPaths = map[string]client.Paths{"a": client.Paths{}, "aaaa": client.Paths{}, "aname": client.Paths{}, "caa": client.Paths{}, "cname": client.Paths{}, "dkim": client.Paths{}, "mx": client.Paths{}, "ns": client.Paths{}, "ptr": client.Paths{}, "spf": client.Paths{}, "srv": client.Paths{}, "tlsa": client.Paths{}, "txt": client.Paths{}}

// checkVariant reports a config whose set value attribute does not match its type.
func (m *DnsRecordsModel) checkVariant() error {
	return client.CheckVariant(m.Type, map[string]attr.Value{
		"a":     m.A,
		"aaaa":  m.Aaaa,
		"aname": m.Aname,
		"caa":   m.Caa,
		"cname": m.Cname,
		"dkim":  m.Dkim,
		"mx":    m.Mx,
		"ns":    m.Ns,
		"ptr":   m.Ptr,
		"spf":   m.Spf,
		"srv":   m.Srv,
		"tlsa":  m.Tlsa,
		"txt":   m.Txt,
	}, DnsRecordsVariants)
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
	if !m.A.IsNull() && !m.A.IsUnknown() {
		v, err := client.ToAPI(m.A, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("a: %w", err)
		}
		out["value"] = v
	}
	if !m.Aaaa.IsNull() && !m.Aaaa.IsUnknown() {
		v, err := client.ToAPI(m.Aaaa, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("aaaa: %w", err)
		}
		out["value"] = v
	}
	if !m.Aname.IsNull() && !m.Aname.IsUnknown() {
		v, err := client.ToAPI(m.Aname, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("aname: %w", err)
		}
		out["value"] = v
	}
	if !m.Caa.IsNull() && !m.Caa.IsUnknown() {
		v, err := client.ToAPI(m.Caa, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("caa: %w", err)
		}
		out["value"] = v
	}
	if !m.Cname.IsNull() && !m.Cname.IsUnknown() {
		v, err := client.ToAPI(m.Cname, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("cname: %w", err)
		}
		out["value"] = v
	}
	if !m.Dkim.IsNull() && !m.Dkim.IsUnknown() {
		v, err := client.ToAPI(m.Dkim, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("dkim: %w", err)
		}
		out["value"] = v
	}
	if !m.Mx.IsNull() && !m.Mx.IsUnknown() {
		v, err := client.ToAPI(m.Mx, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("mx: %w", err)
		}
		out["value"] = v
	}
	if !m.Ns.IsNull() && !m.Ns.IsUnknown() {
		v, err := client.ToAPI(m.Ns, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("ns: %w", err)
		}
		out["value"] = v
	}
	if !m.Ptr.IsNull() && !m.Ptr.IsUnknown() {
		v, err := client.ToAPI(m.Ptr, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("ptr: %w", err)
		}
		out["value"] = v
	}
	if !m.Spf.IsNull() && !m.Spf.IsUnknown() {
		v, err := client.ToAPI(m.Spf, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("spf: %w", err)
		}
		out["value"] = v
	}
	if !m.Srv.IsNull() && !m.Srv.IsUnknown() {
		v, err := client.ToAPI(m.Srv, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("srv: %w", err)
		}
		out["value"] = v
	}
	if !m.Tlsa.IsNull() && !m.Tlsa.IsUnknown() {
		v, err := client.ToAPI(m.Tlsa, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("tlsa: %w", err)
		}
		out["value"] = v
	}
	if !m.Txt.IsNull() && !m.Txt.IsUnknown() {
		v, err := client.ToAPI(m.Txt, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("txt: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.A = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"ip":      types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"country": types.StringType,
	}}}, m.A, client.Variant(c, "a"), true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Aaaa = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"ip":      types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"country": types.StringType,
	}}}, m.Aaaa, client.Variant(c, "aaaa"), true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Aname = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"location":    types.StringType,
		"host_header": types.StringType,
		"port":        types.Int64Type,
	}}, m.Aname, client.Variant(c, "aname"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Caa = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"value": types.StringType,
		"tag":   types.StringType,
	}}, m.Caa, client.Variant(c, "caa"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Cname = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host":        types.StringType,
		"host_header": types.StringType,
		"port":        types.Int64Type,
	}}, m.Cname, client.Variant(c, "cname"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Dkim = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Dkim, client.Variant(c, "dkim"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Mx = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host":     types.StringType,
		"priority": types.Int64Type,
	}}, m.Mx, client.Variant(c, "mx"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Ns = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host": types.StringType,
	}}, m.Ns, client.Variant(c, "ns"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Ptr = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"domain": types.StringType,
	}}, m.Ptr, client.Variant(c, "ptr"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Spf = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Spf, client.Variant(c, "spf"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Srv = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"target":   types.StringType,
		"port":     types.Int64Type,
		"weight":   types.Int64Type,
		"priority": types.Int64Type,
	}}, m.Srv, client.Variant(c, "srv"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Tlsa = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"usage":         types.StringType,
		"selector":      types.StringType,
		"matching_type": types.StringType,
		"certificate":   types.StringType,
	}}, m.Tlsa, client.Variant(c, "tlsa"), true, client.Paths{}).(types.Object)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Txt = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Txt, client.Variant(c, "txt"), true, client.Paths{}).(types.Object)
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
	m.A = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"ip":      types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"country": types.StringType,
	}}}, m.A, client.Variant(c, "a"), keepConfigured, client.Paths{}).(types.List)
	m.Aaaa = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"ip":      types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"country": types.StringType,
	}}}, m.Aaaa, client.Variant(c, "aaaa"), keepConfigured, client.Paths{}).(types.List)
	m.Aname = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"location":    types.StringType,
		"host_header": types.StringType,
		"port":        types.Int64Type,
	}}, m.Aname, client.Variant(c, "aname"), keepConfigured, client.Paths{}).(types.Object)
	m.Caa = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"value": types.StringType,
		"tag":   types.StringType,
	}}, m.Caa, client.Variant(c, "caa"), keepConfigured, client.Paths{}).(types.Object)
	m.Cname = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host":        types.StringType,
		"host_header": types.StringType,
		"port":        types.Int64Type,
	}}, m.Cname, client.Variant(c, "cname"), keepConfigured, client.Paths{}).(types.Object)
	m.Dkim = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Dkim, client.Variant(c, "dkim"), keepConfigured, client.Paths{}).(types.Object)
	m.Mx = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host":     types.StringType,
		"priority": types.Int64Type,
	}}, m.Mx, client.Variant(c, "mx"), keepConfigured, client.Paths{}).(types.Object)
	m.Ns = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"host": types.StringType,
	}}, m.Ns, client.Variant(c, "ns"), keepConfigured, client.Paths{}).(types.Object)
	m.Ptr = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"domain": types.StringType,
	}}, m.Ptr, client.Variant(c, "ptr"), keepConfigured, client.Paths{}).(types.Object)
	m.Spf = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Spf, client.Variant(c, "spf"), keepConfigured, client.Paths{}).(types.Object)
	m.Srv = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"target":   types.StringType,
		"port":     types.Int64Type,
		"weight":   types.Int64Type,
		"priority": types.Int64Type,
	}}, m.Srv, client.Variant(c, "srv"), keepConfigured, client.Paths{}).(types.Object)
	m.Tlsa = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"usage":         types.StringType,
		"selector":      types.StringType,
		"matching_type": types.StringType,
		"certificate":   types.StringType,
	}}, m.Tlsa, client.Variant(c, "tlsa"), keepConfigured, client.Paths{}).(types.Object)
	m.Txt = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"text": types.StringType,
	}}, m.Txt, client.Variant(c, "txt"), keepConfigured, client.Paths{}).(types.Object)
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
	m.A = client.KeepKnown(planned.A, m.A).(types.List)
	m.Aaaa = client.KeepKnown(planned.Aaaa, m.Aaaa).(types.List)
	m.Aname = client.KeepKnown(planned.Aname, m.Aname).(types.Object)
	m.Caa = client.KeepKnown(planned.Caa, m.Caa).(types.Object)
	m.Cname = client.KeepKnown(planned.Cname, m.Cname).(types.Object)
	m.Dkim = client.KeepKnown(planned.Dkim, m.Dkim).(types.Object)
	m.Mx = client.KeepKnown(planned.Mx, m.Mx).(types.Object)
	m.Ns = client.KeepKnown(planned.Ns, m.Ns).(types.Object)
	m.Ptr = client.KeepKnown(planned.Ptr, m.Ptr).(types.Object)
	m.Spf = client.KeepKnown(planned.Spf, m.Spf).(types.Object)
	m.Srv = client.KeepKnown(planned.Srv, m.Srv).(types.Object)
	m.Tlsa = client.KeepKnown(planned.Tlsa, m.Tlsa).(types.Object)
	m.Txt = client.KeepKnown(planned.Txt, m.Txt).(types.Object)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
