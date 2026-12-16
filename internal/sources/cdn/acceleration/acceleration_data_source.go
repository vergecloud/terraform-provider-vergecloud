package acceleration

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &AccelerationDataSource{}

func NewAccelerationDataSource() datasource.DataSource {
	return &AccelerationDataSource{}
}

type AccelerationDataSource struct {
	client *client.Client
}

func (d *AccelerationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acceleration"
}

func (d *AccelerationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a acceleration data source.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"extensions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *AccelerationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for acceleration: %s", err),
		)
		return
	}

	d.client = c
}

func (d *AccelerationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AccelerationModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading acceleration", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no acceleration.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read acceleration data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
