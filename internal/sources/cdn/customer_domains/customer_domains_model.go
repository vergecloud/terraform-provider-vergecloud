package customer_domains

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomerDomainsModel is the Terraform model for customer_domains.
type CustomerDomainsModel struct {
	Domain                types.String `tfsdk:"domain"`
	Upstream              types.String `tfsdk:"upstream"`
	Protocol              types.String `tfsdk:"protocol"`
	Ssl                   types.Object `tfsdk:"ssl"`
	Id                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	Status                types.String `tfsdk:"status"`
	CertificateStatus     types.String `tfsdk:"certificate_status"`
	CertificateExpiryDate types.String `tfsdk:"certificate_expiry_date"`
	Type                  types.String `tfsdk:"type"`
	CnameTarget           types.String `tfsdk:"cname_target"`
	CreatedAt             types.String `tfsdk:"created_at"`
	UpdatedAt             types.String `tfsdk:"updated_at"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *CustomerDomainsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Domain.IsNull() && !m.Domain.IsUnknown() {
		out["domain"] = m.Domain.ValueString()
	}
	if !m.Upstream.IsNull() && !m.Upstream.IsUnknown() {
		out["upstream"] = m.Upstream.ValueString()
	}
	if !m.Protocol.IsNull() && !m.Protocol.IsUnknown() {
		out["protocol"] = m.Protocol.ValueString()
	}
	if !m.Ssl.IsNull() && !m.Ssl.IsUnknown() {
		v, err := client.ToAPI(m.Ssl, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("ssl: %w", err)
		}
		out["ssl"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *CustomerDomainsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["domain"].(string); ok {
		m.Domain = types.StringValue(v)
	} else if m.Domain.IsUnknown() {
		m.Domain = types.StringNull()
	}
	if v, ok := c["upstream"].(string); ok {
		m.Upstream = types.StringValue(v)
	} else if m.Upstream.IsUnknown() {
		m.Upstream = types.StringNull()
	}
	if v, ok := c["protocol"].(string); ok {
		m.Protocol = types.StringValue(v)
	} else if m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Ssl = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"ssl_status":           types.BoolType,
		"fingerprint_status":   types.BoolType,
		"hsts_status":          types.BoolType,
		"hsts_subdomain":       types.BoolType,
		"hsts_preload":         types.BoolType,
		"https_redirect":       types.BoolType,
		"replace_http":         types.BoolType,
		"quic_status":          types.BoolType,
		"tls_version":          types.StringType,
		"hsts_max_age":         types.StringType,
		"certificate_key_type": types.StringType,
	}}, m.Ssl, c["ssl"], true, client.Paths{}).(types.Object)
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
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if v, ok := c["certificate_status"].(string); ok {
		m.CertificateStatus = types.StringValue(v)
	} else if m.CertificateStatus.IsUnknown() {
		m.CertificateStatus = types.StringNull()
	}
	if v, ok := c["certificate_expiry_date"].(string); ok {
		m.CertificateExpiryDate = types.StringValue(v)
	} else if m.CertificateExpiryDate.IsUnknown() {
		m.CertificateExpiryDate = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["cname_target"].(string); ok {
		m.CnameTarget = types.StringValue(v)
	} else if m.CnameTarget.IsUnknown() {
		m.CnameTarget = types.StringNull()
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
func (m *CustomerDomainsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["upstream"].(string); ok {
		m.Upstream = types.StringValue(v)
	} else if !keepConfigured || m.Upstream.IsUnknown() {
		m.Upstream = types.StringNull()
	}
	if v, ok := c["protocol"].(string); ok {
		m.Protocol = types.StringValue(v)
	} else if !keepConfigured || m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}
	m.Ssl = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"ssl_status":           types.BoolType,
		"fingerprint_status":   types.BoolType,
		"hsts_status":          types.BoolType,
		"hsts_subdomain":       types.BoolType,
		"hsts_preload":         types.BoolType,
		"https_redirect":       types.BoolType,
		"replace_http":         types.BoolType,
		"quic_status":          types.BoolType,
		"tls_version":          types.StringType,
		"hsts_max_age":         types.StringType,
		"certificate_key_type": types.StringType,
	}}, m.Ssl, c["ssl"], keepConfigured, client.Paths{}).(types.Object)
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if v, ok := c["certificate_status"].(string); ok {
		m.CertificateStatus = types.StringValue(v)
	} else if !keepConfigured || m.CertificateStatus.IsUnknown() {
		m.CertificateStatus = types.StringNull()
	}
	if v, ok := c["certificate_expiry_date"].(string); ok {
		m.CertificateExpiryDate = types.StringValue(v)
	} else if !keepConfigured || m.CertificateExpiryDate.IsUnknown() {
		m.CertificateExpiryDate = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["cname_target"].(string); ok {
		m.CnameTarget = types.StringValue(v)
	} else if !keepConfigured || m.CnameTarget.IsUnknown() {
		m.CnameTarget = types.StringNull()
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
func (m *CustomerDomainsModel) keepPlanned(planned *CustomerDomainsModel) {
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
	m.Upstream = client.KeepKnown(planned.Upstream, m.Upstream).(types.String)
	m.Protocol = client.KeepKnown(planned.Protocol, m.Protocol).(types.String)
	m.Ssl = client.KeepKnown(planned.Ssl, m.Ssl).(types.Object)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.String)
	m.CertificateStatus = client.KeepKnown(planned.CertificateStatus, m.CertificateStatus).(types.String)
	m.CertificateExpiryDate = client.KeepKnown(planned.CertificateExpiryDate, m.CertificateExpiryDate).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.CnameTarget = client.KeepKnown(planned.CnameTarget, m.CnameTarget).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
}
