package waf

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// WafPackagesModel is the Terraform model for waf_packages.
type WafPackagesModel struct {
	Id        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	IsEnabled types.Bool   `tfsdk:"is_enabled"`
	Domain    types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *WafPackagesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Id.IsNull() && !m.Id.IsUnknown() {
		out["id"] = m.Id.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *WafPackagesModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *WafPackagesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
}
