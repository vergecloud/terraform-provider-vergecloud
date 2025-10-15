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

// HealthCheckZonesDataSource provides access to available health check zones.
type HealthCheckZonesDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
}

// HealthCheckZonesDataSourceModel describes the data source data model.
type HealthCheckZonesDataSourceModel struct {
	Zones []HealthCheckZoneModel `tfsdk:"zones"`
}

// HealthCheckZoneModel describes a health check zone in the data source.
type HealthCheckZoneModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

// NewHealthCheckZonesDataSource creates a new health check zones data source.
func NewHealthCheckZonesDataSource() datasource.DataSource {
	return &HealthCheckZonesDataSource{}
}

// Metadata sets the data source type name.
func (d *HealthCheckZonesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check_zones"
}

// Schema defines the schema for the health check zones data source.
func (d *HealthCheckZonesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch available health check zones.",
		Attributes: map[string]schema.Attribute{
			"zones": schema.ListNestedAttribute{
				MarkdownDescription: "List of available health check zones.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Zone identifier.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Zone name.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *HealthCheckZonesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches health check zones data.
func (d *HealthCheckZonesDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoint for Health Check Zones is finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Health Check Zones Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
