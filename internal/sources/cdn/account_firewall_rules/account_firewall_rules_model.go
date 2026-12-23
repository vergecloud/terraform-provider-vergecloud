package account_firewall_rules

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// AccountFirewallRulesModel is the Terraform model for account_firewall_rules.
type AccountFirewallRulesModel struct {
	Id                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	FilterExpr          types.String `tfsdk:"filter_expr"`
	Action              types.String `tfsdk:"action"`
	Priority            types.Int64  `tfsdk:"priority"`
	IsEnabled           types.Bool   `tfsdk:"is_enabled"`
	Note                types.String `tfsdk:"note"`
	ActionDetails       types.String `tfsdk:"action_details"`
	DomainSelectionType types.String `tfsdk:"domain_selection_type"`
	DomainIds           types.List   `tfsdk:"domain_ids"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *AccountFirewallRulesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Name.IsNull() && !m.Name.IsUnknown() {
		out["name"] = m.Name.ValueString()
	}
	if !m.FilterExpr.IsNull() && !m.FilterExpr.IsUnknown() {
		out["filter_expr"] = m.FilterExpr.ValueString()
	}
	if !m.Action.IsNull() && !m.Action.IsUnknown() {
		out["action"] = m.Action.ValueString()
	}
	if !m.Priority.IsNull() && !m.Priority.IsUnknown() {
		out["priority"] = m.Priority.ValueInt64()
	}
	if !m.IsEnabled.IsNull() && !m.IsEnabled.IsUnknown() {
		out["is_enabled"] = m.IsEnabled.ValueBool()
	}
	if !m.Note.IsNull() && !m.Note.IsUnknown() {
		out["note"] = m.Note.ValueString()
	}
	if !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.ActionDetails.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("action_details: invalid JSON: %w", err)
		}
		out["action_details"] = v
	}
	if !m.DomainSelectionType.IsNull() && !m.DomainSelectionType.IsUnknown() {
		out["domain_selection_type"] = m.DomainSelectionType.ValueString()
	}
	if !m.DomainIds.IsNull() && !m.DomainIds.IsUnknown() {
		v, err := client.ToAPI(m.DomainIds, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("domain_ids: %w", err)
		}
		out["domain_ids"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *AccountFirewallRulesModel) FromMap(c map[string]interface{}) {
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
	if v, ok := c["filter_expr"].(string); ok {
		m.FilterExpr = types.StringValue(v)
	} else if m.FilterExpr.IsUnknown() {
		m.FilterExpr = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else if m.Action.IsUnknown() {
		m.Action = types.StringNull()
	}
	if v, ok := client.Int64(c["priority"]); ok {
		m.Priority = types.Int64Value(v)
	} else if m.Priority.IsUnknown() {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["note"].(string); ok {
		m.Note = types.StringValue(v)
	} else if m.Note.IsUnknown() {
		m.Note = types.StringNull()
	}
	if v, ok := c["action_details"]; ok {
		if m.ActionDetails.IsNull() || m.ActionDetails.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ActionDetails = types.StringValue(string(b))
			}
		}
	} else if m.ActionDetails.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ActionDetails = types.StringNull()
	}
	if v, ok := c["domain_selection_type"].(string); ok {
		m.DomainSelectionType = types.StringValue(v)
	} else if m.DomainSelectionType.IsUnknown() {
		m.DomainSelectionType = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.DomainIds = client.FromAPI(types.ListType{ElemType: types.StringType}, m.DomainIds, c["domain_ids"], true, client.Paths{}).(types.List)
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *AccountFirewallRulesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else if !keepConfigured || m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if v, ok := c["filter_expr"].(string); ok {
		m.FilterExpr = types.StringValue(v)
	} else if !keepConfigured || m.FilterExpr.IsUnknown() {
		m.FilterExpr = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else if !keepConfigured || m.Action.IsUnknown() {
		m.Action = types.StringNull()
	}
	if v, ok := client.Int64(c["priority"]); ok {
		m.Priority = types.Int64Value(v)
	} else if !keepConfigured || m.Priority.IsUnknown() {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else if !keepConfigured || m.IsEnabled.IsUnknown() {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["note"].(string); ok {
		m.Note = types.StringValue(v)
	} else if !keepConfigured || m.Note.IsUnknown() {
		m.Note = types.StringNull()
	}
	if keepConfigured && !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.ActionDetails = client.JSONString(m.ActionDetails, c["action_details"])
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *AccountFirewallRulesModel) keepPlanned(planned *AccountFirewallRulesModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.FilterExpr = client.KeepKnown(planned.FilterExpr, m.FilterExpr).(types.String)
	m.Action = client.KeepKnown(planned.Action, m.Action).(types.String)
	m.Priority = client.KeepKnown(planned.Priority, m.Priority).(types.Int64)
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.Note = client.KeepKnown(planned.Note, m.Note).(types.String)
	m.ActionDetails = client.KeepKnown(planned.ActionDetails, m.ActionDetails).(types.String)
	m.DomainSelectionType = client.KeepKnown(planned.DomainSelectionType, m.DomainSelectionType).(types.String)
	m.DomainIds = client.KeepKnown(planned.DomainIds, m.DomainIds).(types.List)
}
