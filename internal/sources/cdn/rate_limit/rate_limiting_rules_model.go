package rate_limit

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// RateLimitingRulesModel is the Terraform model for rate_limiting_rules.
type RateLimitingRulesModel struct {
	Id             types.String `tfsdk:"id"`
	Action         types.String `tfsdk:"action"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	UrlPattern     types.String `tfsdk:"url_pattern"`
	Description    types.String `tfsdk:"description"`
	ExcludeSources types.String `tfsdk:"exclude_sources"`
	Rate           types.Int64  `tfsdk:"rate"`
	Burst          types.Int64  `tfsdk:"burst"`
	BlockDuration  types.Int64  `tfsdk:"block_duration"`
	TimeDuration   types.Int64  `tfsdk:"time_duration"`
	AllowedMethods types.String `tfsdk:"allowed_methods"`
	ActionDetails  types.String `tfsdk:"action_details"`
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.ExcludeSources.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("exclude_sources: invalid JSON: %w", err)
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.AllowedMethods.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("allowed_methods: invalid JSON: %w", err)
		}
		out["allowed_methods"] = v
	}
	if !m.ActionDetails.IsNull() && !m.ActionDetails.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ActionDetails.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("action_details: invalid JSON: %w", err)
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
	if v, ok := c["exclude_sources"]; ok {
		if m.ExcludeSources.IsNull() || m.ExcludeSources.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.ExcludeSources = types.StringValue(string(b))
			}
		}
	} else if m.ExcludeSources.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.ExcludeSources = types.StringNull()
	}
	if v, ok := c["rate"].(float64); ok {
		m.Rate = types.Int64Value(int64(v))
	} else if m.Rate.IsUnknown() {
		m.Rate = types.Int64Null()
	}
	if v, ok := c["burst"].(float64); ok {
		m.Burst = types.Int64Value(int64(v))
	} else if m.Burst.IsUnknown() {
		m.Burst = types.Int64Null()
	}
	if v, ok := c["block_duration"].(float64); ok {
		m.BlockDuration = types.Int64Value(int64(v))
	} else if m.BlockDuration.IsUnknown() {
		m.BlockDuration = types.Int64Null()
	}
	if v, ok := c["time_duration"].(float64); ok {
		m.TimeDuration = types.Int64Value(int64(v))
	} else if m.TimeDuration.IsUnknown() {
		m.TimeDuration = types.Int64Null()
	}
	if v, ok := c["allowed_methods"]; ok {
		if m.AllowedMethods.IsNull() || m.AllowedMethods.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.AllowedMethods = types.StringValue(string(b))
			}
		}
	} else if m.AllowedMethods.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.AllowedMethods = types.StringNull()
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
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *RateLimitingRulesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["action"].(string); ok {
		m.Action = types.StringValue(v)
	} else {
		m.Action = types.StringNull()
	}
	if v, ok := c["is_enabled"].(bool); ok {
		m.IsEnabled = types.BoolValue(v)
	} else {
		m.IsEnabled = types.BoolNull()
	}
	if v, ok := c["url_pattern"].(string); ok {
		m.UrlPattern = types.StringValue(v)
	} else {
		m.UrlPattern = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else {
		m.Description = types.StringNull()
	}
	if keepConfiguredJSON && !m.ExcludeSources.IsNull() && !m.ExcludeSources.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["exclude_sources"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.ExcludeSources.IsNull() && !m.ExcludeSources.IsUnknown() &&
				json.Unmarshal([]byte(m.ExcludeSources.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.ExcludeSources = types.StringValue(string(b))
			}
		}
	} else {
		m.ExcludeSources = types.StringNull()
	}
	if v, ok := c["rate"].(float64); ok {
		m.Rate = types.Int64Value(int64(v))
	} else {
		m.Rate = types.Int64Null()
	}
	if v, ok := c["burst"].(float64); ok {
		m.Burst = types.Int64Value(int64(v))
	} else {
		m.Burst = types.Int64Null()
	}
	if v, ok := c["block_duration"].(float64); ok {
		m.BlockDuration = types.Int64Value(int64(v))
	} else {
		m.BlockDuration = types.Int64Null()
	}
	if v, ok := c["time_duration"].(float64); ok {
		m.TimeDuration = types.Int64Value(int64(v))
	} else {
		m.TimeDuration = types.Int64Null()
	}
	if keepConfiguredJSON && !m.AllowedMethods.IsNull() && !m.AllowedMethods.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["allowed_methods"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.AllowedMethods.IsNull() && !m.AllowedMethods.IsUnknown() &&
				json.Unmarshal([]byte(m.AllowedMethods.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.AllowedMethods = types.StringValue(string(b))
			}
		}
	} else {
		m.AllowedMethods = types.StringNull()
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
}
