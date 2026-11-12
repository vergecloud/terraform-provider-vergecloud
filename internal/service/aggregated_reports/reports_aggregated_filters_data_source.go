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

var _ datasource.DataSource = &reportsAggregatedFiltersDataSource{}

func ReportsAggregatedFiltersDataSource() datasource.DataSource {
	return &reportsAggregatedFiltersDataSource{}
}

type reportsAggregatedFiltersDataSource struct {
	client *client.Client
}

type ReportsAggregatedFiltersDataSourceModel struct {
	Data types.String `tfsdk:"data"`
}

func (d *reportsAggregatedFiltersDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_reports_aggregated_filters"
}

func (d *reportsAggregatedFiltersDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query aggregated reports filters data",
		Attributes: map[string]schema.Attribute{
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Filters data in JSON format",
			},
		},
	}
}

func (d *reportsAggregatedFiltersDataSource) Configure(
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

func (d *reportsAggregatedFiltersDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ReportsAggregatedFiltersDataSourceModel

	result, _, err := d.client.SDK().
		AggregatedReportsAPI.
		ReportsAggregatedFilters(ctx).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading aggregated reports filters",
			fmt.Sprintf("Could not read aggregated reports filters: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result.Data)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
