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
// or defaulting response must not overwrite them. Unknown values keep the response's.
func (m *FirewallTemplatesModel) keepPlanned(planned *FirewallTemplatesModel) {
	if !planned.Id.IsUnknown() {
		m.Id = planned.Id
	}
	if !planned.Name.IsUnknown() {
		m.Name = planned.Name
	}
	if !planned.Description.IsUnknown() {
		m.Description = planned.Description
	}
	if !planned.Category.IsUnknown() {
		m.Category = planned.Category
	}
	if !planned.RegularExpression.IsUnknown() {
		m.RegularExpression = planned.RegularExpression
	}
	if !planned.Action.IsUnknown() {
		m.Action = planned.Action
	}
	if !planned.ActionDetails.IsUnknown() {
		m.ActionDetails = planned.ActionDetails
	}
	if !planned.Meta.IsUnknown() {
		m.Meta = planned.Meta
	}
	if !planned.Status.IsUnknown() {
		m.Status = planned.Status
	}
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *FirewallTemplatesModel) fillUnknowns() {
	var zero FirewallTemplatesModel
	zero.FromClientModel(&client.FirewallTemplate{})
	if m.Id.IsUnknown() {
		m.Id = zero.Id
	}
	if m.Name.IsUnknown() {
		m.Name = zero.Name
	}
	if m.Description.IsUnknown() {
		m.Description = zero.Description
	}
	if m.Category.IsUnknown() {
		m.Category = zero.Category
	}
	if m.RegularExpression.IsUnknown() {
		m.RegularExpression = zero.RegularExpression
	}
	if m.Action.IsUnknown() {
		m.Action = zero.Action
	}
	if m.ActionDetails.IsUnknown() {
		m.ActionDetails = zero.ActionDetails
	}
	if m.Meta.IsUnknown() {
		m.Meta = zero.Meta
	}
	if m.Status.IsUnknown() {
		m.Status = zero.Status
	}
}
