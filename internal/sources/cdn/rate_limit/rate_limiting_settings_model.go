package rate_limit

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// RateLimitingSettingsModel is the Terraform model for rate_limiting_settings.
type RateLimitingSettingsModel struct {
	DdosDetection  types.Bool   `tfsdk:"ddos_detection"`
	ExcludeSources types.String `tfsdk:"exclude_sources"`
	Domain         types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *RateLimitingSettingsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.DdosDetection.IsNull() && !m.DdosDetection.IsUnknown() {
		out["ddos_detection"] = m.DdosDetection.ValueBool()
	}
	if !m.ExcludeSources.IsNull() && !m.ExcludeSources.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.ExcludeSources.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("exclude_sources: invalid JSON: %w", err)
		}
		out["exclude_sources"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *RateLimitingSettingsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["ddos_detection"].(bool); ok {
		m.DdosDetection = types.BoolValue(v)
	} else if m.DdosDetection.IsUnknown() {
		m.DdosDetection = types.BoolNull()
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
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *RateLimitingSettingsModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["ddos_detection"].(bool); ok {
		m.DdosDetection = types.BoolValue(v)
	} else {
		m.DdosDetection = types.BoolNull()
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
}
