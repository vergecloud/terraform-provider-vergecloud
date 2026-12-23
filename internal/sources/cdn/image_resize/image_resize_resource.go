package image_resize

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &ImageResizeResource{}
var _ resource.ResourceWithImportState = &ImageResizeResource{}

func NewImageResizeResource() resource.Resource {
	return &ImageResizeResource{}
}

type ImageResizeResource struct {
	client *client.Client
}

func (r *ImageResizeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_image_resize"
}

func (r *ImageResizeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a image_resize resource.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"height_by": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"width_by": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"mode": schema.StringAttribute{
				Computed:    true,
				Description: "Whether needs to preserve aspect ratio based on the short/long side of the image (after transforming)",
			},
			"mode_by": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the variable for overriding 'mode' in query string. Acceptable values for that variable are 'f', 's', and 'l'",
			},
			"quality_by": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the variable for setting image quality in query string. Value should be between 1 and 100",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *ImageResizeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for image_resize: %s", err),
		)
		return
	}

	r.client = c
}

func (r *ImageResizeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("Not Supported", "Create is not supported for image_resize")
}

func (r *ImageResizeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ImageResizeModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v/image-resize", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading image_resize", err.Error())
		return
	}

	var result client.ImageResize
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		// An empty body or empty list: the resource no longer exists.
		resp.State.RemoveResource(ctx)
		return
	}

	state.FromClientModel(&result)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refresh reads the image_resize back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *ImageResizeResource) refresh(ctx context.Context, m *ImageResizeModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v/image-resize", url.PathEscape(m.Domain.ValueString())), nil)
	if err != nil {
		return err
	}
	var result client.ImageResize
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromClientModel(&result)
	}
	return err
}

func (r *ImageResizeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "image_resize has no update endpoint; changes require replacement")
}

func (r *ImageResizeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *ImageResizeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
