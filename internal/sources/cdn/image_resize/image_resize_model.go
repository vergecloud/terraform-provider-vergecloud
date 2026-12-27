package image_resize

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// ImageResizeModel is the Terraform model for image_resize.
type ImageResizeModel struct {
	Status    types.String `tfsdk:"status"`
	HeightBy  types.String `tfsdk:"height_by"`
	WidthBy   types.String `tfsdk:"width_by"`
	Mode      types.String `tfsdk:"mode"`
	ModeBy    types.String `tfsdk:"mode_by"`
	QualityBy types.String `tfsdk:"quality_by"`
	Domain    types.String `tfsdk:"domain"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *ImageResizeModel) FromClientModel(c *client.ImageResize) {
	m.Status = types.StringValue(c.Status)
	m.HeightBy = types.StringValue(c.HeightBy)
	m.WidthBy = types.StringValue(c.WidthBy)
	m.Mode = types.StringValue(c.Mode)
	m.ModeBy = types.StringValue(c.ModeBy)
	m.QualityBy = types.StringValue(c.QualityBy)
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values, nested ones too,
// take the response's (see client.KeepKnown).
func (m *ImageResizeModel) keepPlanned(planned *ImageResizeModel) {
	m.Status = client.KeepKnown(planned.Status, m.Status).(types.String)
	m.HeightBy = client.KeepKnown(planned.HeightBy, m.HeightBy).(types.String)
	m.WidthBy = client.KeepKnown(planned.WidthBy, m.WidthBy).(types.String)
	m.Mode = client.KeepKnown(planned.Mode, m.Mode).(types.String)
	m.ModeBy = client.KeepKnown(planned.ModeBy, m.ModeBy).(types.String)
	m.QualityBy = client.KeepKnown(planned.QualityBy, m.QualityBy).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *ImageResizeModel) fillUnknowns() {
	var zero ImageResizeModel
	zero.FromClientModel(&client.ImageResize{})
	m.Status = client.KeepKnown(m.Status, zero.Status).(types.String)
	m.HeightBy = client.KeepKnown(m.HeightBy, zero.HeightBy).(types.String)
	m.WidthBy = client.KeepKnown(m.WidthBy, zero.WidthBy).(types.String)
	m.Mode = client.KeepKnown(m.Mode, zero.Mode).(types.String)
	m.ModeBy = client.KeepKnown(m.ModeBy, zero.ModeBy).(types.String)
	m.QualityBy = client.KeepKnown(m.QualityBy, zero.QualityBy).(types.String)
	m.Domain = client.KeepKnown(m.Domain, zero.Domain).(types.String)
}
