package custom

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomPagesFileModel is the Terraform model for custom_pages_file.
type CustomPagesFileModel struct {
	Id     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Active types.Bool   `tfsdk:"active"`
	Value  types.String `tfsdk:"value"`
	Domain types.String `tfsdk:"domain"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *CustomPagesFileModel) FromClientModel(c *client.CustomPageFileDataAllOfData) {
	m.Id = types.StringValue(c.Id)
	m.Name = types.StringValue(c.Name)
	m.Active = types.BoolValue(c.Active)
	m.Value = types.StringValue(c.Value)
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values, nested ones too,
// take the response's (see client.KeepKnown).
func (m *CustomPagesFileModel) keepPlanned(planned *CustomPagesFileModel) {
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.Name = client.KeepKnown(planned.Name, m.Name).(types.String)
	m.Active = client.KeepKnown(planned.Active, m.Active).(types.Bool)
	m.Value = client.KeepKnown(planned.Value, m.Value).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *CustomPagesFileModel) fillUnknowns() {
	var zero CustomPagesFileModel
	zero.FromClientModel(&client.CustomPageFileDataAllOfData{})
	m.Id = client.KeepKnown(m.Id, zero.Id).(types.String)
	m.Name = client.KeepKnown(m.Name, zero.Name).(types.String)
	m.Active = client.KeepKnown(m.Active, zero.Active).(types.Bool)
	m.Value = client.KeepKnown(m.Value, zero.Value).(types.String)
	m.Domain = client.KeepKnown(m.Domain, zero.Domain).(types.String)
}
