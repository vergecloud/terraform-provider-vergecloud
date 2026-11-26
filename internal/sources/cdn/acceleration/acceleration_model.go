package acceleration

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// AccelerationModel is the Terraform model for acceleration.
type AccelerationModel struct {
	Status     types.String `tfsdk:"status"`
	Extensions types.String `tfsdk:"extensions"`
	Domain     types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *AccelerationModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out["status"] = m.Status.ValueString()
	}
	if !m.Extensions.IsNull() && !m.Extensions.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Extensions.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("extensions: invalid JSON: %w", err)
		}
		out["extensions"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *AccelerationModel) FromMap(c map[string]interface{}) {
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if v, ok := c["extensions"]; ok {
		if m.Extensions.IsNull() || m.Extensions.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Extensions = types.StringValue(string(b))
			}
		}
	} else if m.Extensions.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Extensions = types.StringNull()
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
func (m *AccelerationModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else if !keepConfigured || m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if keepConfigured && !m.Extensions.IsNull() && !m.Extensions.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Extensions = client.JSONString(m.Extensions, c["extensions"])
	}
}
