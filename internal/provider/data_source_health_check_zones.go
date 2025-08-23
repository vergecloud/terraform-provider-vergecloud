// Package provider implements the VergeCloud Terraform provider.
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

// HealthCheckZonesDataSource provides access to available health check zones.
type HealthCheckZonesDataSource struct {
	client *client.Client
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

// Read fetches health check zones data.
func (d *HealthCheckZonesDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data HealthCheckZonesDataSourceModel

	// Make API call to get health check zones
	var apiResponse struct {
		Body []models.HealthCheckZone `json:"body"`
	}

	err := d.client.Get(ctx, "/v1/health-checks/zones", &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read health check zones, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	zones := make([]HealthCheckZoneModel, len(apiResponse.Body))
	for i, zone := range apiResponse.Body {
		zones[i] = HealthCheckZoneModel{
			ID:   types.StringValue(zone.ID),
			Name: types.StringValue(zone.Name),
		}
	}

	data.Zones = zones

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
