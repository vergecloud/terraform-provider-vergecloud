package firewall

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// FirewallTemplatesModel is the Terraform model for firewall_templates.
type FirewallTemplatesModel struct {
	Data types.Object `tfsdk:"data"`
	Id   types.String `tfsdk:"id"`
}

// ToClientModel converts a Terraform model to a client model.
func (m *FirewallTemplatesModel) ToClientModel() *client.FirewallTemplatesShow200Response {
	out := &client.FirewallTemplatesShow200Response{}
	return out
}

// FromClientModel updates the Terraform model from a client model.
func (m *FirewallTemplatesModel) FromClientModel(c *client.FirewallTemplatesShow200Response) {
	{
		src := c.Data
		_ = src
		objTypes := map[string]attr.Type{
			"id":                 types.StringType,
			"name":               types.StringType,
			"description":        types.StringType,
			"category":           types.StringType,
			"regular_expression": types.StringType,
			"action":             types.StringType,
			"action_details":     types.StringType,
			"meta":               types.StringType,
			"status":             types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Data = types.ObjectNull(objTypes)
		} else {
			m.Data = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"id":                 types.StringValue(src.Id),
					"name":               types.StringValue(src.Name),
					"description":        types.StringValue(src.Description),
					"category":           types.StringValue(src.Category),
					"regular_expression": types.StringValue(src.RegularExpression),
					"action":             types.StringValue(src.Action),
					"action_details":     types.StringNull(),
					"meta":               types.StringNull(),
					"status":             types.StringValue(src.Status),
				},
			)
		}
	}
}
