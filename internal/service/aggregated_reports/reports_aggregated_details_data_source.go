package aggregated_reports

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &reportsAggregatedDetailsDataSource{}

func ReportsAggregatedDetailsDataSource() datasource.DataSource {
	return &reportsAggregatedDetailsDataSource{}
}

type reportsAggregatedDetailsDataSource struct {
	client *client.Client
}

type ReportsAggregatedDetailsDataSourceModel struct {
	Data types.String `tfsdk:"data"`
}

func (d *reportsAggregatedDetailsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_reports_aggregated_details"
}

func (d *reportsAggregatedDetailsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query aggregated reports details data",
		Attributes: map[string]schema.Attribute{
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Details data in JSON format",
			},
		},
	}
}

func (d *reportsAggregatedDetailsDataSource) Configure(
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

func (d *reportsAggregatedDetailsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ReportsAggregatedDetailsDataSourceModel

	result, _, err := d.client.SDK().
		AggregatedReportsAPI.
		ReportsAggregatedDetails(ctx).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading aggregated reports details",
			fmt.Sprintf("Could not read aggregated reports details: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result.Data)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
