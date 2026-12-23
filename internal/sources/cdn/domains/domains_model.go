package domains

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// DomainsModel is the Terraform model for domains.
type DomainsModel struct {
	Domain            types.String `tfsdk:"domain"`
	DomainType        types.String `tfsdk:"domain_type"`
	ImportDnsRecords  types.Bool   `tfsdk:"import_dns_records"`
	Id                types.String `tfsdk:"id"`
	AccountId         types.String `tfsdk:"account_id"`
	Name              types.String `tfsdk:"name"`
	CustomNsLimit     types.Int64  `tfsdk:"custom_ns_limit"`
	CnameTarget       types.String `tfsdk:"cname_target"`
	CustomCname       types.String `tfsdk:"custom_cname"`
	Type              types.String `tfsdk:"type"`
	Status            types.String `tfsdk:"status"`
	DnsCloud          types.Bool   `tfsdk:"dns_cloud"`
	FingerprintStatus types.Bool   `tfsdk:"fingerprint_status"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *DomainsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Domain.IsNull() && !m.Domain.IsUnknown() {
		out["domain"] = m.Domain.ValueString()
	}
	if !m.DomainType.IsNull() && !m.DomainType.IsUnknown() {
		out["domain_type"] = m.DomainType.ValueString()
	}
	if !m.ImportDnsRecords.IsNull() && !m.ImportDnsRecords.IsUnknown() {
		out["import_dns_records"] = m.ImportDnsRecords.ValueBool()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *DomainsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["domain"].(string); ok {
		m.Domain = types.StringValue(v)
	} else if m.Domain.IsUnknown() {
		m.Domain = types.StringNull()
	}
	if v, ok := c["domain_type"].(string); ok {
		m.DomainType = types.StringValue(v)
	} else if m.DomainType.IsUnknown() {
		m.DomainType = types.StringNull()
	}
	if v, ok := c["import_dns_records"].(bool); ok {
		m.ImportDnsRecords = types.BoolValue(v)
	} else if m.ImportDnsRecords.IsUnknown() {
		m.ImportDnsRecords = types.BoolNull()
	}
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["account_id"].(string); ok {
		m.AccountId = types.StringValue(v)
	} else if m.AccountId.IsUnknown() {
		m.AccountId = types.StringNull()
	}
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := client.Int64(c["custom_ns_limit"]); ok {
		m.CustomNsLimit = types.Int64Value(v)
	} else if m.CustomNsLimit.IsUnknown() {
		m.CustomNsLimit = types.Int64Null()
	}
	if v, ok := c["cname_target"].(string); ok {
		m.CnameTarget = types.StringValue(v)
	} else if m.CnameTarget.IsUnknown() {
		m.CnameTarget = types.StringNull()
	}
	if v, ok := c["custom_cname"].(string); ok {
		m.CustomCname = types.StringValue(v)
	} else if m.CustomCname.IsUnknown() {
		m.CustomCname = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if v, ok := c["dns_cloud"].(bool); ok {
		m.DnsCloud = types.BoolValue(v)
	} else if m.DnsCloud.IsUnknown() {
		m.DnsCloud = types.BoolNull()
	}
	if v, ok := c["fingerprint_status"].(bool); ok {
		m.FingerprintStatus = types.BoolValue(v)
	} else if m.FingerprintStatus.IsUnknown() {
		m.FingerprintStatus = types.BoolNull()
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
func (m *DomainsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if !keepConfigured || m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["account_id"].(string); ok {
		m.AccountId = types.StringValue(v)
	} else if !keepConfigured || m.AccountId.IsUnknown() {
		m.AccountId = types.StringNull()
	}
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := client.Int64(c["custom_ns_limit"]); ok {
		m.CustomNsLimit = types.Int64Value(v)
	} else if !keepConfigured || m.CustomNsLimit.IsUnknown() {
		m.CustomNsLimit = types.Int64Null()
	}
	if v, ok := c["cname_target"].(string); ok {
		m.CnameTarget = types.StringValue(v)
	} else if !keepConfigured || m.CnameTarget.IsUnknown() {
		m.CnameTarget = types.StringNull()
	}
	if v, ok := c["custom_cname"].(string); ok {
		m.CustomCname = types.StringValue(v)
	} else if !keepConfigured || m.CustomCname.IsUnknown() {
		m.CustomCname = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if v, ok := c["dns_cloud"].(bool); ok {
		m.DnsCloud = types.BoolValue(v)
	} else if !keepConfigured || m.DnsCloud.IsUnknown() {
		m.DnsCloud = types.BoolNull()
	}
	if v, ok := c["fingerprint_status"].(bool); ok {
		m.FingerprintStatus = types.BoolValue(v)
	} else if !keepConfigured || m.FingerprintStatus.IsUnknown() {
		m.FingerprintStatus = types.BoolNull()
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
func (m *DomainsModel) keepPlanned(planned *DomainsModel) {
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
	m.DomainType = client.KeepKnown(planned.DomainType, m.DomainType).(types.String)
	m.ImportDnsRecords = client.KeepKnown(planned.ImportDnsRecords, m.ImportDnsRecords).(types.Bool)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.AccountId = client.KeepKnown(planned.AccountId, m.AccountId).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.CustomNsLimit = client.KeepKnown(planned.CustomNsLimit, m.CustomNsLimit).(types.Int64)
	m.CnameTarget = client.KeepKnown(planned.CnameTarget, m.CnameTarget).(types.String)
	m.CustomCname = client.KeepKnown(planned.CustomCname, m.CustomCname).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.String)
	m.DnsCloud = client.KeepKnown(planned.DnsCloud, m.DnsCloud).(types.Bool)
	m.FingerprintStatus = client.KeepKnown(planned.FingerprintStatus, m.FingerprintStatus).(types.Bool)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
}
