package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &AnalyticsResponseTimeDataSource{}

// NewAnalyticsResponseTimeDataSource is a helper function to simplify the provider implementation.
func NewAnalyticsResponseTimeDataSource() datasource.DataSource {
	return &AnalyticsResponseTimeDataSource{}
}

// AnalyticsResponseTimeDataSource defines the data source implementation.
type AnalyticsResponseTimeDataSource struct {
	client *client.Client
}

// ResponseTimeChartDataModel describes response time chart data.
type ResponseTimeChartDataModel struct {
	Date        types.String  `tfsdk:"date"`
	AverageTime types.Float64 `tfsdk:"average_time"`
	MinTime     types.Float64 `tfsdk:"min_time"`
	MaxTime     types.Float64 `tfsdk:"max_time"`
	P95Time     types.Float64 `tfsdk:"p95_time"`
}

// ResponseTimeStatisticsModel describes response time statistics.
type ResponseTimeStatisticsModel struct {
	OverallAverage types.Float64 `tfsdk:"overall_average"`
	OverallMin     types.Float64 `tfsdk:"overall_min"`
	OverallMax     types.Float64 `tfsdk:"overall_max"`
	OverallP95     types.Float64 `tfsdk:"overall_p95"`
}

// AnalyticsResponseTimeDataSourceModel describes the data source data model.
type AnalyticsResponseTimeDataSourceModel struct {
	DomainName types.String                 `tfsdk:"domain_name"`
	From       types.String                 `tfsdk:"from"`
	To         types.String                 `tfsdk:"to"`
	Charts     []ResponseTimeChartDataModel `tfsdk:"charts"`
	Statistics *ResponseTimeStatisticsModel `tfsdk:"statistics"`
}

// Metadata sets the data source type name.
func (d *AnalyticsResponseTimeDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_analytics_response_time"
}

// Schema defines the schema for the data source.
func (d *AnalyticsResponseTimeDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Analytics response time data source for retrieving performance metrics.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to get response time analytics for",
			},
			"from": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Start date for analytics (ISO 8601 format)",
			},
			"to": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "End date for analytics (ISO 8601 format)",
			},
			"charts": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Response time chart data",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Date of the response time data point",
						},
						"average_time": schema.Float64Attribute{
							Computed:            true,
							MarkdownDescription: "Average response time in milliseconds",
						},
						"min_time": schema.Float64Attribute{
							Computed:            true,
							MarkdownDescription: "Minimum response time in milliseconds",
						},
						"max_time": schema.Float64Attribute{
							Computed:            true,
							MarkdownDescription: "Maximum response time in milliseconds",
						},
						"p95_time": schema.Float64Attribute{
							Computed:            true,
							MarkdownDescription: "95th percentile response time in milliseconds",
						},
					},
				},
			},
			"statistics": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Response time statistics summary",
				Attributes: map[string]schema.Attribute{
					"overall_average": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Overall average response time",
					},
					"overall_min": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Overall minimum response time",
					},
					"overall_max": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Overall maximum response time",
					},
					"overall_p95": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Overall 95th percentile response time",
					},
				},
			},
		},
	}
}

// Configure configures the data source with the provider client.
func (d *AnalyticsResponseTimeDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

// Read fetches response time analytics data.
func (d *AnalyticsResponseTimeDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AnalyticsResponseTimeDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath("/v1/analytics/{domain}/response-time", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	// Add query parameters if provided
	queryParams := make(map[string]string)
	if !data.From.IsNull() && data.From.ValueString() != "" {
		queryParams["from"] = data.From.ValueString()
	}
	if !data.To.IsNull() && data.To.ValueString() != "" {
		queryParams["to"] = data.To.ValueString()
	}

	if len(queryParams) > 0 {
		path = d.client.BuildPathWithQuery(path, queryParams)
	}

	// Define API response structure
	var apiResponse struct {
		Charts []struct {
			Date        string  `json:"date"`
			AverageTime float64 `json:"average_time"`
			MinTime     float64 `json:"min_time"`
			MaxTime     float64 `json:"max_time"`
			P95Time     float64 `json:"p95_time"`
		} `json:"charts"`
		Statistics struct {
			OverallAverage float64 `json:"overall_average"`
			OverallMin     float64 `json:"overall_min"`
			OverallMax     float64 `json:"overall_max"`
			OverallP95     float64 `json:"overall_p95"`
		} `json:"statistics"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read response time analytics, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	charts := make([]ResponseTimeChartDataModel, len(apiResponse.Charts))
	for i, chart := range apiResponse.Charts {
		charts[i] = ResponseTimeChartDataModel{
			Date:        types.StringValue(chart.Date),
			AverageTime: types.Float64Value(chart.AverageTime),
			MinTime:     types.Float64Value(chart.MinTime),
			MaxTime:     types.Float64Value(chart.MaxTime),
			P95Time:     types.Float64Value(chart.P95Time),
		}
	}

	data.Charts = charts
	data.Statistics = &ResponseTimeStatisticsModel{
		OverallAverage: types.Float64Value(apiResponse.Statistics.OverallAverage),
		OverallMin:     types.Float64Value(apiResponse.Statistics.OverallMin),
		OverallMax:     types.Float64Value(apiResponse.Statistics.OverallMax),
		OverallP95:     types.Float64Value(apiResponse.Statistics.OverallP95),
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
