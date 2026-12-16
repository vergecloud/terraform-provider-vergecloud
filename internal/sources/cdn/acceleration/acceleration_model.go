package acceleration

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// AccelerationModel is the Terraform model for acceleration.
type AccelerationModel struct {
	Status     types.String `tfsdk:"status"`
	Extensions types.List   `tfsdk:"extensions"`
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
		v, err := client.ToAPI(m.Extensions, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("extensions: %w", err)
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
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Extensions = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Extensions, c["extensions"], true, client.Paths{}).(types.List)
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
	m.Extensions = client.FromAPI(types.ListType{ElemType: types.StringType}, m.Extensions, c["extensions"], keepConfigured, client.Paths{}).(types.List)
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *AccelerationModel) keepPlanned(planned *AccelerationModel) {
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.String)
	m.Extensions = client.KeepKnown(planned.Extensions, m.Extensions).(types.List)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
