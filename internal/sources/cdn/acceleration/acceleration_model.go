package acceleration

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
		var v interface{}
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
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *AccelerationModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["status"].(string); ok {
		m.Status = types.StringValue(v)
	} else {
		m.Status = types.StringNull()
	}
	if keepConfiguredJSON && !m.Extensions.IsNull() && !m.Extensions.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["extensions"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Extensions.IsNull() && !m.Extensions.IsUnknown() &&
				json.Unmarshal([]byte(m.Extensions.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Extensions = types.StringValue(string(b))
			}
		}
	} else {
		m.Extensions = types.StringNull()
	}
}
