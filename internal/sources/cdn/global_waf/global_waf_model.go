package global_waf

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// GlobalWafModel is the Terraform model for global_waf.
type GlobalWafModel struct {
	Data types.Object `tfsdk:"data"`
}

// ToClientModel converts a Terraform model to a client model.
func (m *GlobalWafModel) ToClientModel() *client.WafPresetsData {
	out := &client.WafPresetsData{}
	return out
}

// FromClientModel updates the Terraform model from a client model.
func (m *GlobalWafModel) FromClientModel(c *client.WafPresetsData) {
	{
		src := c.Data
		_ = src
		objTypes := map[string]attr.Type{
			"presets":  types.StringType,
			"packages": types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Data = types.ObjectNull(objTypes)
		} else {
			m.Data = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"presets":  types.StringNull(),
					"packages": types.StringNull(),
				},
			)
		}
	}
}
