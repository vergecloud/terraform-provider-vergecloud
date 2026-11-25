package custom

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomPagesFileModel is the Terraform model for custom_pages_file.
type CustomPagesFileModel struct {
	Data   types.Object `tfsdk:"data"`
	Domain types.String `tfsdk:"domain"`
	Id     types.String `tfsdk:"id"`
}

// ToClientModel converts a Terraform model to a client model.
func (m *CustomPagesFileModel) ToClientModel() *client.CustomPageFileData {
	out := &client.CustomPageFileData{}
	return out
}

// FromClientModel updates the Terraform model from a client model.
func (m *CustomPagesFileModel) FromClientModel(c *client.CustomPageFileData) {
	{
		src := c.Data
		_ = src
		objTypes := map[string]attr.Type{
			"id":     types.StringType,
			"name":   types.StringType,
			"active": types.BoolType,
			"value":  types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Data = types.ObjectNull(objTypes)
		} else {
			m.Data = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"id":     types.StringValue(src.Id),
					"name":   types.StringValue(src.Name),
					"active": types.BoolValue(src.Active),
					"value":  types.StringValue(src.Value),
				},
			)
		}
	}
}
