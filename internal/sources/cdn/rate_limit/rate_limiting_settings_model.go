package rate_limit

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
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
		var v json.RawMessage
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *RateLimitingSettingsModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["ddos_detection"].(bool); ok {
		m.DdosDetection = types.BoolValue(v)
	} else if !keepConfigured || m.DdosDetection.IsUnknown() {
		m.DdosDetection = types.BoolNull()
	}
	if keepConfigured && !m.ExcludeSources.IsNull() && !m.ExcludeSources.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.ExcludeSources = client.JSONString(m.ExcludeSources, c["exclude_sources"])
	}
}
