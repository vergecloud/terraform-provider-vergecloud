package ssl

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// SslCertModel is the Terraform model for ssl_cert.
type SslCertModel struct {
	Certificate types.String `tfsdk:"certificate"`
	PrivateKey  types.String `tfsdk:"private_key"`
	Id          types.String `tfsdk:"id"`
	Type        types.String `tfsdk:"type"`
	Active      types.Bool   `tfsdk:"active"`
	KeyType     types.String `tfsdk:"key_type"`
	Issuer      types.String `tfsdk:"issuer"`
	IsRevoked   types.Bool   `tfsdk:"is_revoked"`
	ExpiryDate  types.String `tfsdk:"expiry_date"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	Domain      types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *SslCertModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Certificate.IsNull() && !m.Certificate.IsUnknown() {
		out["certificate"] = m.Certificate.ValueString()
	}
	if !m.PrivateKey.IsNull() && !m.PrivateKey.IsUnknown() {
		out["private_key"] = m.PrivateKey.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *SslCertModel) FromMap(c map[string]interface{}) {
	if v, ok := c["certificate"].(string); ok {
		m.Certificate = types.StringValue(v)
	} else if m.Certificate.IsUnknown() {
		m.Certificate = types.StringNull()
	}
	if v, ok := c["private_key"].(string); ok {
		m.PrivateKey = types.StringValue(v)
	} else if m.PrivateKey.IsUnknown() {
		m.PrivateKey = types.StringNull()
	}
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["active"].(bool); ok {
		m.Active = types.BoolValue(v)
	} else if m.Active.IsUnknown() {
		m.Active = types.BoolNull()
	}
	if v, ok := c["key_type"].(string); ok {
		m.KeyType = types.StringValue(v)
	} else if m.KeyType.IsUnknown() {
		m.KeyType = types.StringNull()
	}
	if v, ok := c["issuer"].(string); ok {
		m.Issuer = types.StringValue(v)
	} else if m.Issuer.IsUnknown() {
		m.Issuer = types.StringNull()
	}
	if v, ok := c["is_revoked"].(bool); ok {
		m.IsRevoked = types.BoolValue(v)
	} else if m.IsRevoked.IsUnknown() {
		m.IsRevoked = types.BoolNull()
	}
	if v, ok := c["expiry_date"].(string); ok {
		m.ExpiryDate = types.StringValue(v)
	} else if m.ExpiryDate.IsUnknown() {
		m.ExpiryDate = types.StringNull()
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
func (m *SslCertModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if !keepConfigured || m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["active"].(bool); ok {
		m.Active = types.BoolValue(v)
	} else if !keepConfigured || m.Active.IsUnknown() {
		m.Active = types.BoolNull()
	}
	if v, ok := c["key_type"].(string); ok {
		m.KeyType = types.StringValue(v)
	} else if !keepConfigured || m.KeyType.IsUnknown() {
		m.KeyType = types.StringNull()
	}
	if v, ok := c["issuer"].(string); ok {
		m.Issuer = types.StringValue(v)
	} else if !keepConfigured || m.Issuer.IsUnknown() {
		m.Issuer = types.StringNull()
	}
	if v, ok := c["is_revoked"].(bool); ok {
		m.IsRevoked = types.BoolValue(v)
	} else if !keepConfigured || m.IsRevoked.IsUnknown() {
		m.IsRevoked = types.BoolNull()
	}
	if v, ok := c["expiry_date"].(string); ok {
		m.ExpiryDate = types.StringValue(v)
	} else if !keepConfigured || m.ExpiryDate.IsUnknown() {
		m.ExpiryDate = types.StringNull()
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
func (m *SslCertModel) keepPlanned(planned *SslCertModel) {
	m.Certificate = client.KeepKnown(planned.Certificate, m.Certificate).(types.String)
	m.PrivateKey = client.KeepKnown(planned.PrivateKey, m.PrivateKey).(types.String)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Active = client.KeepKnown(planned.Active, m.Active).(types.Bool)
	m.KeyType = client.KeepKnown(planned.KeyType, m.KeyType).(types.String)
	m.Issuer = client.KeepKnown(planned.Issuer, m.Issuer).(types.String)
	m.IsRevoked = client.KeepKnown(planned.IsRevoked, m.IsRevoked).(types.Bool)
	m.ExpiryDate = client.KeepKnown(planned.ExpiryDate, m.ExpiryDate).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
	m.UpdatedAt = client.KeepKnown(planned.UpdatedAt, m.UpdatedAt).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
