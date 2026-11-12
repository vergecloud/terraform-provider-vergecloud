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

var _ datasource.DataSource = &reportsAggregatedChartsDataSource{}

func ReportsAggregatedChartsDataSource() datasource.DataSource {
	return &reportsAggregatedChartsDataSource{}
}

type reportsAggregatedChartsDataSource struct {
	client *client.Client
}

type ReportsAggregatedChartsDataSourceModel struct {
	Data types.String `tfsdk:"data"`
}

func (d *reportsAggregatedChartsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_reports_aggregated_charts"
}

func (d *reportsAggregatedChartsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query aggregated reports charts data",
		Attributes: map[string]schema.Attribute{
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Charts data in JSON format",
			},
		},
	}
}

func (d *reportsAggregatedChartsDataSource) Configure(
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

func (d *reportsAggregatedChartsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ReportsAggregatedChartsDataSourceModel

	result, _, err := d.client.SDK().
		AggregatedReportsAPI.
		ReportsAggregatedCharts(ctx).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading aggregated reports charts",
			fmt.Sprintf("Could not read aggregated reports charts: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result.Data)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
