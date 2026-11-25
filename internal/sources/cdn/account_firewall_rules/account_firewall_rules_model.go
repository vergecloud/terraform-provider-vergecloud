package account_firewall_rules

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
	DomainIds           types.String `tfsdk:"domain_ids"`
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.ActionDetails.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("action_details: invalid JSON: %w", err)
		}
		out["action_details"] = v
	}
	if !m.DomainSelectionType.IsNull() && !m.DomainSelectionType.IsUnknown() {
		out["domain_selection_type"] = m.DomainSelectionType.ValueString()
	}
	if !m.DomainIds.IsNull() && !m.DomainIds.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.DomainIds.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("domain_ids: invalid JSON: %w", err)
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
	if v, ok := c["priority"].(float64); ok {
		m.Priority = types.Int64Value(int64(v))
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
	if v, ok := c["domain_ids"]; ok {
		if m.DomainIds.IsNull() || m.DomainIds.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.DomainIds = types.StringValue(string(b))
			}
		}
	} else if m.DomainIds.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.DomainIds = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *AccountFirewallRulesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["name"].(string); ok {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := c["filter_expr"].(string); ok {
		m.FilterExpr = types.StringValue(v)
	} else {
		m.FilterExpr = types.StringNull()
	}
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else {
		m.Action = types.StringNull()
	}
	if v, ok := c["priority"].(float64); ok {
		m.Priority = types.Int64Value(int64(v))
	} else {
		m.Priority = types.Int64Null()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["note"].(string); ok {
		m.Note = types.StringValue(v)
	} else {
		m.Note = types.StringNull()
	}
	if keepConfiguredJSON && !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["action_details"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() &&
				json.Unmarshal([]byte(m.ActionDetails.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ActionDetails = types.StringValue(string(b))
			}
		}
	} else {
		m.ActionDetails = types.StringNull()
	}
	if v, ok := c["domain_selection_type"].(string); ok {
		m.DomainSelectionType = types.StringValue(v)
	} else {
		m.DomainSelectionType = types.StringNull()
	}
	if keepConfiguredJSON && !m.DomainIds.IsNull() && !m.DomainIds.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["domain_ids"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.DomainIds.IsNull() && !m.DomainIds.IsUnknown() &&
				json.Unmarshal([]byte(m.DomainIds.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.DomainIds = types.StringValue(string(b))
			}
		}
	} else {
		m.DomainIds = types.StringNull()
	}
}
