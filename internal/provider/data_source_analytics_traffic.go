package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &AnalyticsTrafficDataSource{}

// NewAnalyticsTrafficDataSource creates a new analytics traffic data source.
func NewAnalyticsTrafficDataSource() datasource.DataSource {
	return &AnalyticsTrafficDataSource{}
}

// AnalyticsTrafficDataSource defines the data source implementation.
type AnalyticsTrafficDataSource struct {
	client *client.Client
}

// TrafficChartDataModel represents traffic chart data.
type TrafficChartDataModel struct {
	Date     types.String `tfsdk:"date"`
	Bytes    types.Int64  `tfsdk:"bytes"`
	Hits     types.Int64  `tfsdk:"hits"`
	Cached   types.Int64  `tfsdk:"cached"`
	Uncached types.Int64  `tfsdk:"uncached"`
}

// TrafficStatisticsModel represents traffic statistics.
type TrafficStatisticsModel struct {
	TotalBytes types.Int64   `tfsdk:"total_bytes"`
	TotalHits  types.Int64   `tfsdk:"total_hits"`
	CacheRatio types.Float64 `tfsdk:"cache_ratio"`
	PeakTime   types.String  `tfsdk:"peak_time"`
}

// AnalyticsTrafficDataSourceModel describes the data source data model.
type AnalyticsTrafficDataSourceModel struct {
	DomainName types.String            `tfsdk:"domain_name"`
	From       types.String            `tfsdk:"from"`
	To         types.String            `tfsdk:"to"`
	Charts     []TrafficChartDataModel `tfsdk:"charts"`
	Statistics *TrafficStatisticsModel `tfsdk:"statistics"`
}

// Metadata sets the data source type name.
func (d *AnalyticsTrafficDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_analytics_traffic"
}

// Schema defines the schema for the data source.
func (d *AnalyticsTrafficDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Traffic analytics data for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to get traffic analytics for",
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
				MarkdownDescription: "Traffic chart data points",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Date of the data point",
						},
						"bytes": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Total bytes transferred",
						},
						"hits": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Total number of hits",
						},
						"cached": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of cached hits",
						},
						"uncached": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of uncached hits",
						},
					},
				},
			},
			"statistics": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Traffic statistics summary",
				Attributes: map[string]schema.Attribute{
					"total_bytes": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total bytes transferred in the period",
					},
					"total_hits": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total hits in the period",
					},
					"cache_ratio": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Cache hit ratio as a percentage",
					},
					"peak_time": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Time of peak traffic",
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *AnalyticsTrafficDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches traffic analytics data.
func (d *AnalyticsTrafficDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data AnalyticsTrafficDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/analytics/{domain}/traffic", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Add query parameters if provided
	if !data.From.IsNull() || !data.To.IsNull() {
		queryParams := make([]string, 0)
		if !data.From.IsNull() {
			queryParams = append(queryParams, "from="+data.From.ValueString())
		}
		if !data.To.IsNull() {
			queryParams = append(queryParams, "to="+data.To.ValueString())
		}
		if len(queryParams) > 0 {
			path = path + "?" + strings.Join(queryParams, "&")
		}
	}

	// Make API call to get traffic analytics
	var apiResponse struct {
		Charts []struct {
			Date     string `json:"date"`
			Bytes    int64  `json:"bytes"`
			Hits     int64  `json:"hits"`
			Cached   int64  `json:"cached"`
			Uncached int64  `json:"uncached"`
		} `json:"charts"`
		Statistics struct {
			TotalBytes int64   `json:"total_bytes"`
			TotalHits  int64   `json:"total_hits"`
			CacheRatio float64 `json:"cache_ratio"`
			PeakTime   string  `json:"peak_time"`
		} `json:"statistics"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read traffic analytics, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	charts := make([]TrafficChartDataModel, len(apiResponse.Charts))
	for i, chart := range apiResponse.Charts {
		charts[i] = TrafficChartDataModel{
			Date:     types.StringValue(chart.Date),
			Bytes:    types.Int64Value(chart.Bytes),
			Hits:     types.Int64Value(chart.Hits),
			Cached:   types.Int64Value(chart.Cached),
			Uncached: types.Int64Value(chart.Uncached),
		}
	}

	data.Charts = charts
	data.Statistics = &TrafficStatisticsModel{
		TotalBytes: types.Int64Value(apiResponse.Statistics.TotalBytes),
		TotalHits:  types.Int64Value(apiResponse.Statistics.TotalHits),
		CacheRatio: types.Float64Value(apiResponse.Statistics.CacheRatio),
		PeakTime:   types.StringValue(apiResponse.Statistics.PeakTime),
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
