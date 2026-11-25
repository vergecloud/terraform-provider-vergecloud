package custom

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomPagesModel is the Terraform model for custom_pages.
type CustomPagesModel struct {
	Data   types.Object `tfsdk:"data"`
	Domain types.String `tfsdk:"domain"`
}

// ToClientModel converts a Terraform model to a client model.
func (m *CustomPagesModel) ToClientModel() *client.CustomPagesData {
	out := &client.CustomPagesData{}
	return out
}

// FromClientModel updates the Terraform model from a client model.
func (m *CustomPagesModel) FromClientModel(c *client.CustomPagesData) {
	{
		src := c.Data
		_ = src
		objTypes := map[string]attr.Type{
			"under_construction":  types.StringType,
			"firewall_error":      types.StringType,
			"waf_protection":      types.StringType,
			"rate_limit_exceeded": types.StringType,
			"secure_link_expired": types.StringType,
			"secure_link_invalid": types.StringType,
			"error_500":           types.StringType,
			"ddos_js":             types.StringType,
			"ddos_captcha":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Data = types.ObjectNull(objTypes)
		} else {
			m.Data = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"under_construction":  types.StringNull(),
					"firewall_error":      types.StringNull(),
					"waf_protection":      types.StringNull(),
					"rate_limit_exceeded": types.StringNull(),
					"secure_link_expired": types.StringNull(),
					"secure_link_invalid": types.StringNull(),
					"error_500":           types.StringNull(),
					"ddos_js":             types.StringNull(),
					"ddos_captcha":        types.StringNull(),
				},
			)
		}
	}
}
