package domains

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// DomainsHostHeaderWhitelistsModel is the Terraform model for domains_host_header_whitelists.
type DomainsHostHeaderWhitelistsModel struct {
	TargetAccount       types.String `tfsdk:"target_account"`
	GloballyWhitelisted types.Bool   `tfsdk:"globally_whitelisted"`
	Domain              types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *DomainsHostHeaderWhitelistsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.TargetAccount.IsNull() && !m.TargetAccount.IsUnknown() {
		out["target_account"] = m.TargetAccount.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *DomainsHostHeaderWhitelistsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["target_account"].(string); ok {
		m.TargetAccount = types.StringValue(v)
	} else if m.TargetAccount.IsUnknown() {
		m.TargetAccount = types.StringNull()
	}
	if v, ok := c["globally_whitelisted"].(bool); ok {
		m.GloballyWhitelisted = types.BoolValue(v)
	} else if m.GloballyWhitelisted.IsUnknown() {
		m.GloballyWhitelisted = types.BoolNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *DomainsHostHeaderWhitelistsModel) keepPlanned(planned *DomainsHostHeaderWhitelistsModel) {
	m.TargetAccount = client.KeepKnown(planned.TargetAccount, m.TargetAccount).(types.String)
	m.GloballyWhitelisted = client.KeepKnown(planned.GloballyWhitelisted, m.GloballyWhitelisted).(types.Bool)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
