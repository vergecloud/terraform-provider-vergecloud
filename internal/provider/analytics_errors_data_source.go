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
var _ datasource.DataSource = &AnalyticsErrorsDataSource{}

// NewAnalyticsErrorsDataSource is a helper function to simplify the provider implementation.
func NewAnalyticsErrorsDataSource() datasource.DataSource {
	return &AnalyticsErrorsDataSource{}
}

// AnalyticsErrorsDataSource defines the data source implementation.
type AnalyticsErrorsDataSource struct {
	client *client.Client
}

// ErrorChartDataModel describes error chart data.
type ErrorChartDataModel struct {
	Date       types.String `tfsdk:"date"`
	StatusCode types.String `tfsdk:"status_code"`
	Count      types.Int64  `tfsdk:"count"`
}

// ErrorStatisticsModel describes error statistics.
type ErrorStatisticsModel struct {
	TotalErrors types.Int64  `tfsdk:"total_errors"`
	TopError    types.String `tfsdk:"top_error"`
}

// AnalyticsErrorsDataSourceModel describes the data source data model.
type AnalyticsErrorsDataSourceModel struct {
	DomainName types.String          `tfsdk:"domain_name"`
	From       types.String          `tfsdk:"from"`
	To         types.String          `tfsdk:"to"`
	Charts     []ErrorChartDataModel `tfsdk:"charts"`
	Statistics *ErrorStatisticsModel `tfsdk:"statistics"`
}

// Metadata sets the data source type name.
func (d *AnalyticsErrorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_analytics_errors"
}

// Schema defines the schema for the data source.
func (d *AnalyticsErrorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Analytics errors data source for retrieving error analytics and statistics.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to get error analytics for",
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
				MarkdownDescription: "Error chart data",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Date of the error data point",
						},
						"status_code": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "HTTP status code",
						},
						"count": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Number of errors",
						},
					},
				},
			},
			"statistics": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Error statistics summary",
				Attributes: map[string]schema.Attribute{
					"total_errors": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total number of errors",
					},
					"top_error": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Most common error status code",
					},
				},
			},
		},
	}
}

// Configure configures the data source with the provider client.
func (d *AnalyticsErrorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// Read fetches error analytics data.
func (d *AnalyticsErrorsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AnalyticsErrorsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath("/v1/analytics/{domain}/errors", map[string]string{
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
			Date       string `json:"date"`
			StatusCode string `json:"status_code"`
			Count      int64  `json:"count"`
		} `json:"charts"`
		Statistics struct {
			TotalErrors int64  `json:"total_errors"`
			TopError    string `json:"top_error"`
		} `json:"statistics"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read error analytics, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	charts := make([]ErrorChartDataModel, len(apiResponse.Charts))
	for i, chart := range apiResponse.Charts {
		charts[i] = ErrorChartDataModel{
			Date:       types.StringValue(chart.Date),
			StatusCode: types.StringValue(chart.StatusCode),
			Count:      types.Int64Value(chart.Count),
		}
	}

	data.Charts = charts
	data.Statistics = &ErrorStatisticsModel{
		TotalErrors: types.Int64Value(apiResponse.Statistics.TotalErrors),
		TopError:    types.StringValue(apiResponse.Statistics.TopError),
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
