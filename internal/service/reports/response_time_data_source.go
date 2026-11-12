package reports

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &responseTimeDataSource{}

func ResponseTimeDataSource() datasource.DataSource {
	return &responseTimeDataSource{}
}

type responseTimeDataSource struct {
	client *client.Client
}

type ResponseTimeDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	HasData    types.Bool   `tfsdk:"has_data"`
}

func (d *responseTimeDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_response_time"
}

func (d *responseTimeDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query response time report for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"has_data": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether report has data available",
			},
		},
	}
}

func (d *responseTimeDataSource) Configure(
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

func (d *responseTimeDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ResponseTimeDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ReportsAPI.
		ReportsResponseTimeIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading response time report",
			fmt.Sprintf("Could not read response time report: %s", err.Error()),
		)
		return
	}

	hasData := result.Data != nil
	data.HasData = types.BoolValue(hasData)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
