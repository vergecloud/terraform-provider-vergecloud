package custom_pages

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &customPagesUpdateDataSource{}

func CustomPagesUpdateDataSource() datasource.DataSource {
	return &customPagesUpdateDataSource{}
}

type customPagesUpdateDataSource struct {
	client *client.Client
}

type CustomPagesUpdateDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Data       types.String `tfsdk:"data"`
}

func (d *customPagesUpdateDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_custom_pages_update"
}

func (d *customPagesUpdateDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read custom pages update status",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Update status data in JSON format",
			},
		},
	}
}

func (d *customPagesUpdateDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected datasource configuration type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	d.client = client
}

func (d *customPagesUpdateDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data CustomPagesUpdateDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		CustomPagesAPI.
		CustomPagesUpdate(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading custom pages update status",
			fmt.Sprintf("Could not read custom pages update status: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
