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

var _ datasource.DataSource = &customPagesFileShowDataSource{}

func CustomPagesFileShowDataSource() datasource.DataSource {
	return &customPagesFileShowDataSource{}
}

type customPagesFileShowDataSource struct {
	client *client.Client
}

type CustomPagesFileShowDataSourceModel struct {
	DomainName     types.String `tfsdk:"domain_name"`
	CustomPageFile types.String `tfsdk:"custom_page_file"`
	Data           types.String `tfsdk:"data"`
}

func (d *customPagesFileShowDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_custom_pages_file_show"
}

func (d *customPagesFileShowDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get specific custom page file for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"custom_page_file": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Custom page file identifier",
			},
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Custom page file data in JSON format",
			},
		},
	}
}

func (d *customPagesFileShowDataSource) Configure(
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

func (d *customPagesFileShowDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data CustomPagesFileShowDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	customPageFile := data.CustomPageFile.ValueString()

	result, _, err := d.client.SDK().
		CustomPagesAPI.
		CustomPagesFileShow(ctx, domain, customPageFile).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading custom page file",
			fmt.Sprintf("Could not read custom page file: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
