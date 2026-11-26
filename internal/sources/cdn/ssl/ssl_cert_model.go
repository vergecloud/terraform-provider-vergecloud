package ssl

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// SslCertModel is the Terraform model for ssl_cert.
type SslCertModel struct {
	Id          types.String `tfsdk:"id"`
	Type        types.String `tfsdk:"type"`
	Active      types.Bool   `tfsdk:"active"`
	KeyType     types.String `tfsdk:"key_type"`
	DomainNames types.List   `tfsdk:"domain_names"`
	Issuer      types.String `tfsdk:"issuer"`
	IsRevoked   types.Bool   `tfsdk:"is_revoked"`
	ExpiryDate  types.String `tfsdk:"expiry_date"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	Certificate types.String `tfsdk:"certificate"`
	PrivateKey  types.String `tfsdk:"private_key"`
	Domain      types.String `tfsdk:"domain"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *SslCertModel) FromClientModel(c *client.SslCertGet200ResponseAllOfData) {
	m.Id = types.StringValue(c.Id)
	m.Type = types.StringValue(c.Type)
	m.Active = types.BoolValue(c.Active)
	m.KeyType = types.StringValue(c.KeyType)
	m.DomainNames = func() types.List {
		vs := make([]attr.Value, len(c.DomainNames))
		for i, x := range c.DomainNames {
			vs[i] = types.StringValue(x)
		}
		return types.ListValueMust(types.StringType, vs)
	}()
	m.Issuer = types.StringValue(c.Issuer)
	m.IsRevoked = types.BoolValue(c.IsRevoked)
	m.ExpiryDate = types.StringValue(c.ExpiryDate)
	m.CreatedAt = types.StringValue(c.CreatedAt)
	m.UpdatedAt = types.StringValue(c.UpdatedAt)
	m.Certificate = types.StringValue(c.Certificate)
	m.PrivateKey = types.StringValue(c.PrivateKey)
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values keep the response's.
func (m *SslCertModel) keepPlanned(planned *SslCertModel) {
	if !planned.Id.IsUnknown() {
		m.Id = planned.Id
	}
	if !planned.Type.IsUnknown() {
		m.Type = planned.Type
	}
	if !planned.Active.IsUnknown() {
		m.Active = planned.Active
	}
	if !planned.KeyType.IsUnknown() {
		m.KeyType = planned.KeyType
	}
	if !planned.DomainNames.IsUnknown() {
		m.DomainNames = planned.DomainNames
	}
	if !planned.Issuer.IsUnknown() {
		m.Issuer = planned.Issuer
	}
	if !planned.IsRevoked.IsUnknown() {
		m.IsRevoked = planned.IsRevoked
	}
	if !planned.ExpiryDate.IsUnknown() {
		m.ExpiryDate = planned.ExpiryDate
	}
	if !planned.CreatedAt.IsUnknown() {
		m.CreatedAt = planned.CreatedAt
	}
	if !planned.UpdatedAt.IsUnknown() {
		m.UpdatedAt = planned.UpdatedAt
	}
	if !planned.Certificate.IsUnknown() {
		m.Certificate = planned.Certificate
	}
	if !planned.PrivateKey.IsUnknown() {
		m.PrivateKey = planned.PrivateKey
	}
	if !planned.Domain.IsUnknown() {
		m.Domain = planned.Domain
	}
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *SslCertModel) fillUnknowns() {
	var zero SslCertModel
	zero.FromClientModel(&client.SslCertGet200ResponseAllOfData{})
	if m.Id.IsUnknown() {
		m.Id = zero.Id
	}
	if m.Type.IsUnknown() {
		m.Type = zero.Type
	}
	if m.Active.IsUnknown() {
		m.Active = zero.Active
	}
	if m.KeyType.IsUnknown() {
		m.KeyType = zero.KeyType
	}
	if m.DomainNames.IsUnknown() {
		m.DomainNames = zero.DomainNames
	}
	if m.Issuer.IsUnknown() {
		m.Issuer = zero.Issuer
	}
	if m.IsRevoked.IsUnknown() {
		m.IsRevoked = zero.IsRevoked
	}
	if m.ExpiryDate.IsUnknown() {
		m.ExpiryDate = zero.ExpiryDate
	}
	if m.CreatedAt.IsUnknown() {
		m.CreatedAt = zero.CreatedAt
	}
	if m.UpdatedAt.IsUnknown() {
		m.UpdatedAt = zero.UpdatedAt
	}
	if m.Certificate.IsUnknown() {
		m.Certificate = zero.Certificate
	}
	if m.PrivateKey.IsUnknown() {
		m.PrivateKey = zero.PrivateKey
	}
	if m.Domain.IsUnknown() {
		m.Domain = zero.Domain
	}
}
