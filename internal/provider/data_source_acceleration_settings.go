// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// AccelerationSettingsDataSource provides access to acceleration settings for a domain.
type AccelerationSettingsDataSource struct {
	// SDK client root; all operations will be migrated to use this client.
	client *vergecloud.VergeCloud
}

// AccelerationSettingsDataSourceModel describes the data source data model.
type AccelerationSettingsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Status     types.String `tfsdk:"status"`
	Extensions types.List   `tfsdk:"extensions"`
}

// NewAccelerationSettingsDataSource creates a new acceleration settings data source.
func NewAccelerationSettingsDataSource() datasource.DataSource {
	return &AccelerationSettingsDataSource{}
}

// Metadata sets the data source type name
// Metadata sets the data source type name.
func (d *AccelerationSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_acceleration_settings"
}

// Schema defines the schema for the acceleration settings data source.
func (d *AccelerationSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch acceleration settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch acceleration settings for.",
				Required:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Acceleration status (enabled, disabled).",
				Computed:            true,
			},
			"extensions": schema.ListAttribute{
				MarkdownDescription: "List of file extensions to accelerate.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *AccelerationSettingsDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud SDK client, got: %T", req.ProviderData),
		)
		return
	}

	d.client = sdk
}

// Read fetches acceleration settings data.
func (d *AccelerationSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoints for Acceleration Settings are finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Acceleration Settings Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
