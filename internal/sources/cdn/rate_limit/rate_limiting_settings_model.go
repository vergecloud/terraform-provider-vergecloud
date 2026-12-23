package rate_limit

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// RateLimitingSettingsModel is the Terraform model for rate_limiting_settings.
type RateLimitingSettingsModel struct {
	DdosDetection  types.Bool   `tfsdk:"ddos_detection"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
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
		v, err := client.ToAPI(m.ExcludeSources, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("exclude_sources: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.ExcludeSources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ExcludeSources, c["exclude_sources"], true, client.Paths{}).(types.List)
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
	m.ExcludeSources = client.FromAPI(types.ListType{ElemType: types.StringType}, m.ExcludeSources, c["exclude_sources"], keepConfigured, client.Paths{}).(types.List)
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *RateLimitingSettingsModel) keepPlanned(planned *RateLimitingSettingsModel) {
	m.DdosDetection = client.KeepKnown(planned.DdosDetection, m.DdosDetection).(types.Bool)
	m.ExcludeSources = client.KeepKnown(planned.ExcludeSources, m.ExcludeSources).(types.List)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
