package rate_limit

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// RateLimitingRulesModel is the Terraform model for rate_limiting_rules.
type RateLimitingRulesModel struct {
	Id             types.String `tfsdk:"id"`
	Action         types.String `tfsdk:"action"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	UrlPattern     types.String `tfsdk:"url_pattern"`
	Description    types.String `tfsdk:"description"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
	Rate           types.Int64  `tfsdk:"rate"`
	Burst          types.Int64  `tfsdk:"burst"`
	BlockDuration  types.Int64  `tfsdk:"block_duration"`
	TimeDuration   types.Int64  `tfsdk:"time_duration"`
	AllowedMethods types.List   `tfsdk:"allowed_methods"`
	ActionDetails  types.Object `tfsdk:"action_details"`
	Domain         types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *RateLimitingRulesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Action.IsNull() && !m.Action.IsUnknown() {
		out["action"] = m.Action.ValueString()
	}
	if !m.IsEnabled.IsNull() && !m.IsEnabled.IsUnknown() {
		out["is_enabled"] = m.IsEnabled.ValueBool()
	}
	if !m.UrlPattern.IsNull() && !m.UrlPattern.IsUnknown() {
		out["url_pattern"] = m.UrlPattern.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.ExcludeSources.IsNull() && !m.ExcludeSources.IsUnknown() {
		v, err := client.ToAPI(m.ExcludeSources, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("exclude_sources: %w", err)
		}
		out["exclude_sources"] = v
	}
	if !m.Rate.IsNull() && !m.Rate.IsUnknown() {
		out["rate"] = m.Rate.ValueInt64()
	}
	if !m.Burst.IsNull() && !m.Burst.IsUnknown() {
		out["burst"] = m.Burst.ValueInt64()
	}
	if !m.BlockDuration.IsNull() && !m.BlockDuration.IsUnknown() {
		out["block_duration"] = m.BlockDuration.ValueInt64()
	}
	if !m.TimeDuration.IsNull() && !m.TimeDuration.IsUnknown() {
		out["time_duration"] = m.TimeDuration.ValueInt64()
	}
	if !m.AllowedMethods.IsNull() && !m.AllowedMethods.IsUnknown() {
		v, err := client.ToAPI(m.AllowedMethods, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("allowed_methods: %w", err)
		}
		out["allowed_methods"] = v
	}
	if !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() {
		v, err := client.ToAPI(m.ActionDetails, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("action_details: %w", err)
		}
		out["action_details"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *RateLimitingRulesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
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
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else if m.UrlPattern.IsUnknown() {
		m.UrlPattern = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ExcludeSources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ExcludeSources, c["exclude_sources"], true, client.Paths{}).(types.List)
	if v, ok := client.Int64(c["rate"]); ok {
		m.Rate = types.Int64Value(v)
	} else if m.Rate.IsUnknown() {
		m.Rate = types.Int64Null()
	}
	if v, ok := client.Int64(c["burst"]); ok {
		m.Burst = types.Int64Value(v)
	} else if m.Burst.IsUnknown() {
		m.Burst = types.Int64Null()
	}
	if v, ok := client.Int64(c["block_duration"]); ok {
		m.BlockDuration = types.Int64Value(v)
	} else if m.BlockDuration.IsUnknown() {
		m.BlockDuration = types.Int64Null()
	}
	if v, ok := client.Int64(c["time_duration"]); ok {
		m.TimeDuration = types.Int64Value(v)
	} else if m.TimeDuration.IsUnknown() {
		m.TimeDuration = types.Int64Null()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.AllowedMethods = client.FromAPI(types.ListType{ElemType: types.StringType}, m.AllowedMethods, c["allowed_methods"], true, client.Paths{}).(types.List)
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ActionDetails = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"mode":       types.Int64Type,
		"ttl":        types.Int64Type,
		"https_only": types.BoolType,
	}}, m.ActionDetails, c["action_details"], true, client.Paths{}).(types.Object)
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *RateLimitingRulesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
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
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else if !keepConfigured || m.UrlPattern.IsUnknown() {
		m.UrlPattern = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if !keepConfigured || m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	m.ExcludeSources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ExcludeSources, c["exclude_sources"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := client.Int64(c["rate"]); ok {
		m.Rate = types.Int64Value(v)
	} else if !keepConfigured || m.Rate.IsUnknown() {
		m.Rate = types.Int64Null()
	}
	if v, ok := client.Int64(c["burst"]); ok {
		m.Burst = types.Int64Value(v)
	} else if !keepConfigured || m.Burst.IsUnknown() {
		m.Burst = types.Int64Null()
	}
	if v, ok := client.Int64(c["block_duration"]); ok {
		m.BlockDuration = types.Int64Value(v)
	} else if !keepConfigured || m.BlockDuration.IsUnknown() {
		m.BlockDuration = types.Int64Null()
	}
	if v, ok := client.Int64(c["time_duration"]); ok {
		m.TimeDuration = types.Int64Value(v)
	} else if !keepConfigured || m.TimeDuration.IsUnknown() {
		m.TimeDuration = types.Int64Null()
	}
	m.AllowedMethods = client.FromAPI(types.ListType{ElemType: types.StringType}, m.AllowedMethods, c["allowed_methods"], keepConfigured, client.Paths{}).(types.List)
	m.ActionDetails = client.FromAPI(types.ObjectType{AttrTypes: map[string]attr.Type{
		"mode":       types.Int64Type,
		"ttl":        types.Int64Type,
		"https_only": types.BoolType,
	}}, m.ActionDetails, c["action_details"], keepConfigured, client.Paths{}).(types.Object)
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *RateLimitingRulesModel) keepPlanned(planned *RateLimitingRulesModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Action = client.KeepKnown(planned.Action, m.Action).(types.String)
	m.IsEnabled = client.KeepKnown(planned.IsEnabled, m.IsEnabled).(types.Bool)
	m.UrlPattern = client.KeepKnown(planned.UrlPattern, m.UrlPattern).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.ExcludeSources = client.KeepKnown(planned.ExcludeSources, m.ExcludeSources).(types.List)
	m.Rate = client.KeepKnown(planned.Rate, m.Rate).(types.Int64)
	m.Burst = client.KeepKnown(planned.Burst, m.Burst).(types.Int64)
	m.BlockDuration = client.KeepKnown(planned.BlockDuration, m.BlockDuration).(types.Int64)
	m.TimeDuration = client.KeepKnown(planned.TimeDuration, m.TimeDuration).(types.Int64)
	m.AllowedMethods = client.KeepKnown(planned.AllowedMethods, m.AllowedMethods).(types.List)
	m.ActionDetails = client.KeepKnown(planned.ActionDetails, m.ActionDetails).(types.Object)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
