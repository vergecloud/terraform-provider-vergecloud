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
// or defaulting response must not overwrite them. Unknown values keep the response's.
func (m *ImageResizeModel) keepPlanned(planned *ImageResizeModel) {
	if !planned.Status.IsUnknown() {
		m.Status = planned.Status
	}
	if !planned.HeightBy.IsUnknown() {
		m.HeightBy = planned.HeightBy
	}
	if !planned.WidthBy.IsUnknown() {
		m.WidthBy = planned.WidthBy
	}
	if !planned.Mode.IsUnknown() {
		m.Mode = planned.Mode
	}
	if !planned.ModeBy.IsUnknown() {
		m.ModeBy = planned.ModeBy
	}
	if !planned.QualityBy.IsUnknown() {
		m.QualityBy = planned.QualityBy
	}
	if !planned.Domain.IsUnknown() {
		m.Domain = planned.Domain
	}
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *ImageResizeModel) fillUnknowns() {
	var zero ImageResizeModel
	zero.FromClientModel(&client.ImageResize{})
	if m.Status.IsUnknown() {
		m.Status = zero.Status
	}
	if m.HeightBy.IsUnknown() {
		m.HeightBy = zero.HeightBy
	}
	if m.WidthBy.IsUnknown() {
		m.WidthBy = zero.WidthBy
	}
	if m.Mode.IsUnknown() {
		m.Mode = zero.Mode
	}
	if m.ModeBy.IsUnknown() {
		m.ModeBy = zero.ModeBy
	}
	if m.QualityBy.IsUnknown() {
		m.QualityBy = zero.QualityBy
	}
	if m.Domain.IsUnknown() {
		m.Domain = zero.Domain
	}
}
