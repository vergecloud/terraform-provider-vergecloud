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
// or defaulting response must not overwrite them. Unknown values keep the response's.
func (m *CustomPagesFileModel) keepPlanned(planned *CustomPagesFileModel) {
	if !planned.Id.IsUnknown() {
		m.Id = planned.Id
	}
	if !planned.Name.IsUnknown() {
		m.Name = planned.Name
	}
	if !planned.Active.IsUnknown() {
		m.Active = planned.Active
	}
	if !planned.Value.IsUnknown() {
		m.Value = planned.Value
	}
	if !planned.Domain.IsUnknown() {
		m.Domain = planned.Domain
	}
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *CustomPagesFileModel) fillUnknowns() {
	var zero CustomPagesFileModel
	zero.FromClientModel(&client.CustomPageFileDataAllOfData{})
	if m.Id.IsUnknown() {
		m.Id = zero.Id
	}
	if m.Name.IsUnknown() {
		m.Name = zero.Name
	}
	if m.Active.IsUnknown() {
		m.Active = zero.Active
	}
	if m.Value.IsUnknown() {
		m.Value = zero.Value
	}
	if m.Domain.IsUnknown() {
		m.Domain = zero.Domain
	}
}
