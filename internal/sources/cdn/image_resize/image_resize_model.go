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

// ToClientModel converts a Terraform model to a client model.
func (m *ImageResizeModel) ToClientModel() *client.ImageResize {
	out := &client.ImageResize{}
	if !m.Status.IsNull() && !m.Status.IsUnknown() {
		out.Status = m.Status.ValueString()
	}
	if !m.HeightBy.IsNull() && !m.HeightBy.IsUnknown() {
		out.HeightBy = m.HeightBy.ValueString()
	}
	if !m.WidthBy.IsNull() && !m.WidthBy.IsUnknown() {
		out.WidthBy = m.WidthBy.ValueString()
	}
	if !m.Mode.IsNull() && !m.Mode.IsUnknown() {
		out.Mode = m.Mode.ValueString()
	}
	if !m.ModeBy.IsNull() && !m.ModeBy.IsUnknown() {
		out.ModeBy = m.ModeBy.ValueString()
	}
	if !m.QualityBy.IsNull() && !m.QualityBy.IsUnknown() {
		out.QualityBy = m.QualityBy.ValueString()
	}
	return out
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
