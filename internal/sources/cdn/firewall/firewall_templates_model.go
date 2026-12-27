package firewall

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// FirewallTemplatesModel is the Terraform model for firewall_templates.
type FirewallTemplatesModel struct {
	Id                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Description       types.String `tfsdk:"description"`
	Category          types.String `tfsdk:"category"`
	RegularExpression types.String `tfsdk:"regular_expression"`
	Action            types.String `tfsdk:"action"`
	ActionDetails     types.Object `tfsdk:"action_details"`
	Meta              types.Object `tfsdk:"meta"`
	Status            types.String `tfsdk:"status"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *FirewallTemplatesModel) FromClientModel(c *client.FirewallTemplate) {
	m.Id = types.StringValue(c.Id)
	m.Name = types.StringValue(c.Name)
	m.Description = types.StringValue(c.Description)
	m.Category = types.StringValue(c.Category)
	m.RegularExpression = types.StringValue(c.RegularExpression)
	m.Action = types.StringValue(c.Action)
	{
		src := c.ActionDetails
		objTypes := map[string]attr.Type{
			"mode":       types.Int64Type,
			"ttl":        types.Int64Type,
			"https_only": types.BoolType,
			"rlimit":     types.BoolType,
			"challenge":  types.BoolType,
			"waf":        types.BoolType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.ActionDetails = types.ObjectNull(objTypes)
		} else {
			m.ActionDetails = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"mode":       types.Int64Value(int64(src.Mode)),
					"ttl":        types.Int64Value(int64(src.Ttl)),
					"https_only": types.BoolValue(src.HttpsOnly),
					"rlimit":     types.BoolValue(src.Rlimit),
					"challenge":  types.BoolValue(src.Challenge),
					"waf":        types.BoolValue(src.Waf),
				},
			)
		}
	}
	{
		src := c.Meta
		objTypes := map[string]attr.Type{
			"icon":  types.StringType,
			"color": types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Meta = types.ObjectNull(objTypes)
		} else {
			m.Meta = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"icon":  types.StringValue(src.Icon),
					"color": types.StringValue(src.Color),
				},
			)
		}
	}
	m.Status = types.StringValue(c.Status)
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values, nested ones too,
// take the response's (see client.KeepKnown).
func (m *FirewallTemplatesModel) keepPlanned(planned *FirewallTemplatesModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Category = client.KeepKnown(planned.Category, m.Category).(types.String)
	m.RegularExpression = client.KeepKnown(planned.RegularExpression, m.RegularExpression).(types.String)
	m.Action = client.KeepKnown(planned.Action, m.Action).(types.String)
	m.ActionDetails = client.KeepKnown(planned.ActionDetails, m.ActionDetails).(types.Object)
	m.Meta = client.KeepKnown(planned.Meta, m.Meta).(types.Object)
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.String)
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *FirewallTemplatesModel) fillUnknowns() {
	var zero FirewallTemplatesModel
	zero.FromClientModel(&client.FirewallTemplate{})
	m.Id = client.KeepKnown(m.Id, zero.Id).(types.String)
	m.Name = client.KeepKnown(m.Name, zero.Name).(types.String)
	m.Description = client.KeepKnown(m.Description, zero.Description).(types.String)
	m.Category = client.KeepKnown(m.Category, zero.Category).(types.String)
	m.RegularExpression = client.KeepKnown(m.RegularExpression, zero.RegularExpression).(types.String)
	m.Action = client.KeepKnown(m.Action, zero.Action).(types.String)
	m.ActionDetails = client.KeepKnown(m.ActionDetails, zero.ActionDetails).(types.Object)
	m.Meta = client.KeepKnown(m.Meta, zero.Meta).(types.Object)
	m.Status = client.KeepKnown(m.Status, zero.Status).(types.String)
}
