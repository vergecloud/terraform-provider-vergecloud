package image_resize

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &ImageResizeDataSource{}

func NewImageResizeDataSource() datasource.DataSource {
	return &ImageResizeDataSource{}
}

type ImageResizeDataSource struct {
	client *client.Client
}

func (d *ImageResizeDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_image_resize"
}

func (d *ImageResizeDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a image_resize data source.",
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
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *ImageResizeDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for image_resize: %s", err),
		)
		return
	}

	d.client = c
}

func (d *ImageResizeDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ImageResizeModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v/image-resize", url.PathEscape(config.Domain.ValueString())), nil)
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
		resp.Diagnostics.AddError("Not Found", "The API returned no image_resize.")
		return
	}

	config.FromClientModel(&result)

	tflog.Trace(ctx, "read image_resize data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
