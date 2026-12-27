package ddos

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// DdosRulesModel is the Terraform model for ddos_rules.
type DdosRulesModel struct {
	Id          types.String `tfsdk:"id"`
	UrlPattern  types.String `tfsdk:"url_pattern"`
	Sources     types.List   `tfsdk:"sources"`
	Description types.String `tfsdk:"description"`
	Action      types.String `tfsdk:"action"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	Domain      types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *DdosRulesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.UrlPattern.IsNull() && !m.UrlPattern.IsUnknown() {
		out["url_pattern"] = m.UrlPattern.ValueString()
	}
	if !m.Sources.IsNull() && !m.Sources.IsUnknown() {
		v, err := client.ToAPI(m.Sources, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("sources: %w", err)
		}
		out["sources"] = v
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Action.IsNull() && !m.Action.IsUnknown() {
		out["action"] = m.Action.ValueString()
	}
	if !m.IsEnabled.IsNull() && !m.IsEnabled.IsUnknown() {
		out["is_enabled"] = m.IsEnabled.ValueBool()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *DdosRulesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else if m.UrlPattern.IsUnknown() {
		m.UrlPattern = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Sources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Sources, c["sources"], true, client.Paths{}).(types.List)
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else if m.Action.IsUnknown() {
		m.Action = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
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
func (m *DdosRulesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else if !keepConfigured || m.UrlPattern.IsUnknown() {
		m.UrlPattern = types.StringNull()
	}
	m.Sources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Sources, c["sources"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if !keepConfigured || m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else if !keepConfigured || m.Action.IsUnknown() {
		m.Action = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if !keepConfigured || m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *DdosRulesModel) keepPlanned(planned *DdosRulesModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.UrlPattern = client.KeepKnown(planned.UrlPattern, m.UrlPattern).(types.String)
	m.Sources = client.KeepKnown(planned.Sources, m.Sources).(types.List)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Action = client.KeepKnown(planned.Action, m.Action).(types.String)
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
