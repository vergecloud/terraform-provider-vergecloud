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
var _ datasource.DataSource = &AnalyticsAttacksDataSource{}

// NewAnalyticsAttacksDataSource creates a new analytics attacks data source.
func NewAnalyticsAttacksDataSource() datasource.DataSource {
	return &AnalyticsAttacksDataSource{}
}

// AnalyticsAttacksDataSource defines the data source implementation.
type AnalyticsAttacksDataSource struct {
	client *client.Client
}

// AttackChartDataModel represents attack chart data.
type AttackChartDataModel struct {
	Date  types.String `tfsdk:"date"`
	Total types.Int64  `tfsdk:"total"`
}

// AttackStatisticsModel represents attack statistics.
type AttackStatisticsModel struct {
	TotalAttacks types.Int64  `tfsdk:"total_attacks"`
	TopAttacks   types.String `tfsdk:"top_attacks"`
}

// AttackDetailModel represents detailed attack information.
type AttackDetailModel struct {
	ID              types.String `tfsdk:"id"`
	Timestamp       types.String `tfsdk:"timestamp"`
	AttackerIP      types.String `tfsdk:"attacker_ip"`
	AttackerCountry types.String `tfsdk:"attacker_country"`
	Method          types.String `tfsdk:"method"`
	URI             types.String `tfsdk:"uri"`
	URIArgs         types.String `tfsdk:"uri_args"`
	UserAgent       types.List   `tfsdk:"user_agent"`
	Host            types.List   `tfsdk:"host"`
	Cookie          types.List   `tfsdk:"cookie"`
	Alerts          types.List   `tfsdk:"alerts"`
}

// AnalyticsAttacksDataSourceModel describes the data source data model.
type AnalyticsAttacksDataSourceModel struct {
	DomainName types.String           `tfsdk:"domain_name"`
	From       types.String           `tfsdk:"from"`
	To         types.String           `tfsdk:"to"`
	Charts     []AttackChartDataModel `tfsdk:"charts"`
	Statistics *AttackStatisticsModel `tfsdk:"statistics"`
	Details    []AttackDetailModel    `tfsdk:"details"`
}

// Metadata sets the data source type name.
func (d *AnalyticsAttacksDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_analytics_attacks"
}

// Schema defines the schema for the data source.
func (d *AnalyticsAttacksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Attack analytics data for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to get attack analytics for",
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
				MarkdownDescription: "Attack chart data points",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Date of the data point",
						},
						"total": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Total number of attacks",
						},
					},
				},
			},
			"statistics": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Attack statistics summary",
				Attributes: map[string]schema.Attribute{
					"total_attacks": schema.Int64Attribute{
						Computed:            true,
						MarkdownDescription: "Total attacks in the period",
					},
					"top_attacks": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Time of peak attacks",
					},
				},
			},
			"details": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Detailed attack information",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attack identifier",
						},
						"timestamp": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attack timestamp",
						},
						"attacker_ip": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attacker IP address",
						},
						"attacker_country": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attacker country",
						},
						"method": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "HTTP method used",
						},
						"uri": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Requested URI",
						},
						"uri_args": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "URI arguments",
						},
						"user_agent": schema.ListAttribute{
							Computed:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "User agent strings",
						},
						"host": schema.ListAttribute{
							Computed:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "Host headers",
						},
						"cookie": schema.ListAttribute{
							Computed:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "Cookie headers",
						},
						"alerts": schema.ListAttribute{
							Computed:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "Security alerts triggered",
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *AnalyticsAttacksDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches attack analytics data.
func (d *AnalyticsAttacksDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data AnalyticsAttacksDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/analytics/{domain}/attacks", map[string]string{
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

	// Make API call to get attack analytics
	var apiResponse struct {
		Charts []struct {
			Date  string `json:"date"`
			Total int64  `json:"total"`
		} `json:"charts"`
		Statistics struct {
			TotalAttacks int64  `json:"total_attacks"`
			TopAttacks   string `json:"top_attacks"`
		} `json:"statistics"`
		Details []struct {
			ID              string   `json:"id"`
			Timestamp       string   `json:"timestamp"`
			AttackerIP      string   `json:"attacker_ip"`
			AttackerCountry string   `json:"attacker_country"`
			Method          string   `json:"method"`
			URI             string   `json:"uri"`
			URIArgs         string   `json:"uri_args"`
			UserAgent       []string `json:"user_agent"`
			Host            []string `json:"host"`
			Cookie          []string `json:"cookie"`
			Alerts          []string `json:"alerts"`
		} `json:"details"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read attack analytics, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	charts := make([]AttackChartDataModel, len(apiResponse.Charts))
	for i, chart := range apiResponse.Charts {
		charts[i] = AttackChartDataModel{
			Date:  types.StringValue(chart.Date),
			Total: types.Int64Value(chart.Total),
		}
	}

	details := make([]AttackDetailModel, len(apiResponse.Details))
	for i, detail := range apiResponse.Details {
		userAgent, _ := types.ListValueFrom(ctx, types.StringType, detail.UserAgent)
		host, _ := types.ListValueFrom(ctx, types.StringType, detail.Host)
		cookie, _ := types.ListValueFrom(ctx, types.StringType, detail.Cookie)
		alerts, _ := types.ListValueFrom(ctx, types.StringType, detail.Alerts)

		details[i] = AttackDetailModel{
			ID:              types.StringValue(detail.ID),
			Timestamp:       types.StringValue(detail.Timestamp),
			AttackerIP:      types.StringValue(detail.AttackerIP),
			AttackerCountry: types.StringValue(detail.AttackerCountry),
			Method:          types.StringValue(detail.Method),
			URI:             types.StringValue(detail.URI),
			URIArgs:         types.StringValue(detail.URIArgs),
			UserAgent:       userAgent,
			Host:            host,
			Cookie:          cookie,
			Alerts:          alerts,
		}
	}

	data.Charts = charts
	data.Details = details
	data.Statistics = &AttackStatisticsModel{
		TotalAttacks: types.Int64Value(apiResponse.Statistics.TotalAttacks),
		TopAttacks:   types.StringValue(apiResponse.Statistics.TopAttacks),
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
