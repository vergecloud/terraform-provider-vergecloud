package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &UsageTrackingDataSource{}

// NewUsageTrackingDataSource is a helper function to simplify the provider implementation.
func NewUsageTrackingDataSource() datasource.DataSource {
	return &UsageTrackingDataSource{}
}

// UsageTrackingDataSource defines the data source implementation.
type UsageTrackingDataSource struct {
	client *vergecloud.VergeCloud
}

// UsageTrackingDataSourceModel describes the data source data model.
type UsageTrackingDataSourceModel struct {
	Period      types.String `tfsdk:"period"`
	Usage       types.Map    `tfsdk:"usage"`
	Limits      types.Map    `tfsdk:"limits"`
	LastUpdated types.String `tfsdk:"last_updated"`
}

// Metadata sets the data source type name.
func (d *UsageTrackingDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_usage_tracking"
}

// Schema defines the schema for the data source.
func (d *UsageTrackingDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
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
func (d *UsageTrackingDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}
	vc, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}
	d.client = vc
}

// Read fetches usage tracking data.
func (d *UsageTrackingDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data UsageTrackingDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "data source", "usage_tracking_data_source")
	return
}
