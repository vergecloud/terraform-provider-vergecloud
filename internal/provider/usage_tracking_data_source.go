package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &UsageTrackingDataSource{}

// NewUsageTrackingDataSource is a helper function to simplify the provider implementation.
func NewUsageTrackingDataSource() datasource.DataSource {
	return &UsageTrackingDataSource{}
}

// UsageTrackingDataSource defines the data source implementation.
type UsageTrackingDataSource struct {
	client *client.Client
}

// UsageTrackingDataSourceModel describes the data source data model.
type UsageTrackingDataSourceModel struct {
	Period      types.String `tfsdk:"period"`
	Usage       types.Map    `tfsdk:"usage"`
	Limits      types.Map    `tfsdk:"limits"`
	LastUpdated types.String `tfsdk:"last_updated"`
}

// Metadata sets the data source type name.
func (d *UsageTrackingDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_usage_tracking"
}

// Schema defines the schema for the data source.
func (d *UsageTrackingDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Usage tracking data source for retrieving billing and usage information.",
		Attributes: map[string]schema.Attribute{
			"period": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Usage period to retrieve (current, previous, or specific date range)",
			},
			"usage": schema.MapAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Current usage metrics",
			},
			"limits": schema.MapAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Usage limits for the current plan",
			},
			"last_updated": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when usage data was last updated",
			},
		},
	}
}

// Configure configures the data source with the provider client.
func (d *UsageTrackingDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// Read fetches usage tracking data.
func (d *UsageTrackingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data UsageTrackingDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build API path
	path := "/v1/billing/usage"
	if !data.Period.IsNull() && data.Period.ValueString() != "" {
		path = d.client.BuildPath("/v1/billing/usage?period={period}", map[string]string{
			"period": data.Period.ValueString(),
		})
	}

	// Call API
	var usageData models.UsageTracking
	err := d.client.Get(ctx, path, &usageData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read usage tracking data, got error: %s", err),
		)
		return
	}

	// Convert usage map to types.Map
	usageMap := make(map[string]string)
	for key, value := range usageData.Usage {
		usageMap[key] = fmt.Sprintf("%v", value)
	}

	usageTypesMap, diags := types.MapValueFrom(ctx, types.StringType, usageMap)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Convert limits map to types.Map
	limitsMap := make(map[string]string)
	for key, value := range usageData.Limits {
		limitsMap[key] = fmt.Sprintf("%v", value)
	}

	limitsTypesMap, diags := types.MapValueFrom(ctx, types.StringType, limitsMap)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Map API response to data source model
	data.Period = types.StringValue(usageData.Period)
	data.Usage = usageTypesMap
	data.Limits = limitsTypesMap

	if !usageData.LastUpdated.IsZero() {
		data.LastUpdated = types.StringValue(usageData.LastUpdated.Format("2006-01-02T15:04:05Z"))
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
