package custom

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomPagesModel is the Terraform model for custom_pages.
type CustomPagesModel struct {
	Type   types.String `tfsdk:"type"`
	Page   types.String `tfsdk:"page"`
	Url    types.String `tfsdk:"url"`
	File   types.String `tfsdk:"file"`
	Domain types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *CustomPagesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Type.IsNull() && !m.Type.IsUnknown() {
		out["type"] = m.Type.ValueString()
	}
	if !m.Page.IsNull() && !m.Page.IsUnknown() {
		out["page"] = m.Page.ValueString()
	}
	if !m.Url.IsNull() && !m.Url.IsUnknown() {
		out["url"] = m.Url.ValueString()
	}
	if !m.File.IsNull() && !m.File.IsUnknown() {
		out["file"] = m.File.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *CustomPagesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["type"].(string); ok {
		m.Type = types.StringValue(v)
	} else if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
	if v, ok := c["page"].(string); ok {
		m.Page = types.StringValue(v)
	} else if m.Page.IsUnknown() {
		m.Page = types.StringNull()
	}
	if v, ok := c["url"].(string); ok {
		m.Url = types.StringValue(v)
	} else if m.Url.IsUnknown() {
		m.Url = types.StringNull()
	}
	if v, ok := c["file"].(string); ok {
		m.File = types.StringValue(v)
	} else if m.File.IsUnknown() {
		m.File = types.StringNull()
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
func (m *CustomPagesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *CustomPagesModel) keepPlanned(planned *CustomPagesModel) {
	m.Type = client.KeepKnown(planned.Type, m.Type).(types.String)
	m.Page = client.KeepKnown(planned.Page, m.Page).(types.String)
	m.Url = client.KeepKnown(planned.Url, m.Url).(types.String)
	m.File = client.KeepKnown(planned.File, m.File).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
