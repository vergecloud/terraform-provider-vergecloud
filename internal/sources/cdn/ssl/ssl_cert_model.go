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

// ToClientModel converts a Terraform model to a client model.
func (m *SslCertModel) ToClientModel() *client.SslCertGet200ResponseAllOfData {
	out := &client.SslCertGet200ResponseAllOfData{}
	if !m.Id.IsNull() && !m.Id.IsUnknown() {
		out.Id = m.Id.ValueString()
	}
	if !m.Type.IsNull() && !m.Type.IsUnknown() {
		out.Type = m.Type.ValueString()
	}
	if !m.Active.IsNull() && !m.Active.IsUnknown() {
		out.Active = m.Active.ValueBool()
	}
	if !m.KeyType.IsNull() && !m.KeyType.IsUnknown() {
		out.KeyType = m.KeyType.ValueString()
	}
	if !m.Issuer.IsNull() && !m.Issuer.IsUnknown() {
		out.Issuer = m.Issuer.ValueString()
	}
	if !m.IsRevoked.IsNull() && !m.IsRevoked.IsUnknown() {
		out.IsRevoked = m.IsRevoked.ValueBool()
	}
	if !m.ExpiryDate.IsNull() && !m.ExpiryDate.IsUnknown() {
		out.ExpiryDate = m.ExpiryDate.ValueString()
	}
	if !m.CreatedAt.IsNull() && !m.CreatedAt.IsUnknown() {
		out.CreatedAt = m.CreatedAt.ValueString()
	}
	if !m.UpdatedAt.IsNull() && !m.UpdatedAt.IsUnknown() {
		out.UpdatedAt = m.UpdatedAt.ValueString()
	}
	if !m.Certificate.IsNull() && !m.Certificate.IsUnknown() {
		out.Certificate = m.Certificate.ValueString()
	}
	if !m.PrivateKey.IsNull() && !m.PrivateKey.IsUnknown() {
		out.PrivateKey = m.PrivateKey.ValueString()
	}
	return out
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
