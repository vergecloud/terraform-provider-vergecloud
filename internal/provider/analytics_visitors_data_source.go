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
var _ datasource.DataSource = &AnalyticsVisitorsDataSource{}

// NewAnalyticsVisitorsDataSource is a helper function to simplify the provider implementation.
func NewAnalyticsVisitorsDataSource() datasource.DataSource {
	return &AnalyticsVisitorsDataSource{}
}

// AnalyticsVisitorsDataSource defines the data source implementation.
type AnalyticsVisitorsDataSource struct {
	client *client.Client
}

// VisitorChartDataModel describes visitor chart data.
type VisitorChartDataModel struct {
	Date           types.String `tfsdk:"date"`
	UniqueVisitors types.Int64  `tfsdk:"unique_visitors"`
	PageViews      types.Int64  `tfsdk:"page_views"`
	Requests       types.Int64  `tfsdk:"requests"`
}

// VisitorStatisticsModel describes visitor statistics.
type VisitorStatisticsModel struct {
	TotalUniqueVisitors types.Int64 `tfsdk:"total_unique_visitors"`
	TotalPageViews      types.Int64 `tfsdk:"total_page_views"`
	TotalRequests       types.Int64 `tfsdk:"total_requests"`
	AverageSessionTime  types.Int64 `tfsdk:"average_session_time"`
}

// TopCountryModel describes top country data.
type TopCountryModel struct {
	Country  types.String `tfsdk:"country"`
	Code     types.String `tfsdk:"code"`
	Visitors types.Int64  `tfsdk:"visitors"`
}

// AnalyticsVisitorsDataSourceModel describes the data source data model.
type AnalyticsVisitorsDataSourceModel struct {
	DomainName   types.String            `tfsdk:"domain_name"`
	From         types.String            `tfsdk:"from"`
	To           types.String            `tfsdk:"to"`
	Charts       []VisitorChartDataModel `tfsdk:"charts"`
	Statistics   *VisitorStatisticsModel `tfsdk:"statistics"`
	TopCountries []TopCountryModel       `tfsdk:"top_countries"`
}

// Metadata sets the data source type name.
func (d *AnalyticsVisitorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_analytics_visitors"
}

// Schema defines the schema for the data source.
func (d *AnalyticsVisitorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Analytics visitors data source for retrieving visitor analytics and statistics.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to get visitor analytics for",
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
				MarkdownDescription: "Visitor chart data",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Date of the visitor data point",
						},
						"unique_visitors": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of unique visitors",
						},
						"page_views": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of page views",
						},
						"requests": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of requests",
						},
					},
				},
			},
			"statistics": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Visitor statistics summary",
				Attributes: map[string]schema.Attribute{
					"total_unique_visitors": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total number of unique visitors",
					},
					"total_page_views": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total number of page views",
					},
					"total_requests": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total number of requests",
					},
					"average_session_time": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Average session time in seconds",
					},
				},
			},
			"top_countries": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Top countries by visitor count",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"country": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Country name",
						},
						"code": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Country code",
						},
						"visitors": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of visitors from this country",
						},
					},
				},
			},
		},
	}
}

// Configure configures the data source with the provider client.
func (d *AnalyticsVisitorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// Read fetches visitor analytics data.
func (d *AnalyticsVisitorsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AnalyticsVisitorsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath("/v1/analytics/{domain}/visitors", map[string]string{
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
			Date           string `json:"date"`
			UniqueVisitors int64  `json:"unique_visitors"`
			PageViews      int64  `json:"page_views"`
			Requests       int64  `json:"requests"`
		} `json:"charts"`
		Statistics struct {
			TotalUniqueVisitors int64 `json:"total_unique_visitors"`
			TotalPageViews      int64 `json:"total_page_views"`
			TotalRequests       int64 `json:"total_requests"`
			AverageSessionTime  int64 `json:"average_session_time"`
		} `json:"statistics"`
		TopCountries []struct {
			Country  string `json:"country"`
			Code     string `json:"code"`
			Visitors int64  `json:"visitors"`
		} `json:"top_countries"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read visitor analytics, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	charts := make([]VisitorChartDataModel, len(apiResponse.Charts))
	for i, chart := range apiResponse.Charts {
		charts[i] = VisitorChartDataModel{
			Date:           types.StringValue(chart.Date),
			UniqueVisitors: types.Int64Value(chart.UniqueVisitors),
			PageViews:      types.Int64Value(chart.PageViews),
			Requests:       types.Int64Value(chart.Requests),
		}
	}

	topCountries := make([]TopCountryModel, len(apiResponse.TopCountries))
	for i, country := range apiResponse.TopCountries {
		topCountries[i] = TopCountryModel{
			Country:  types.StringValue(country.Country),
			Code:     types.StringValue(country.Code),
			Visitors: types.Int64Value(country.Visitors),
		}
	}

	data.Charts = charts
	data.TopCountries = topCountries
	data.Statistics = &VisitorStatisticsModel{
		TotalUniqueVisitors: types.Int64Value(apiResponse.Statistics.TotalUniqueVisitors),
		TotalPageViews:      types.Int64Value(apiResponse.Statistics.TotalPageViews),
		TotalRequests:       types.Int64Value(apiResponse.Statistics.TotalRequests),
		AverageSessionTime:  types.Int64Value(apiResponse.Statistics.AverageSessionTime),
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
