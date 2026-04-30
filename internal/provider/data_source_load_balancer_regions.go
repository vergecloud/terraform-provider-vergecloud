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

// LoadBalancerRegionsDataSource provides access to available load balancer regions.
type LoadBalancerRegionsDataSource struct {
	client *client.Client
}

// LoadBalancerRegionsDataSourceModel describes the data source data model.
type LoadBalancerRegionsDataSourceModel struct {
	DomainName types.String              `tfsdk:"domain_name"`
	Regions    []LoadBalancerRegionModel `tfsdk:"regions"`
}

// LoadBalancerRegionModel describes a load balancer region in the data source.
type LoadBalancerRegionModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Region types.String `tfsdk:"region"`
}

// LoadBalancerRegionsDataSourceFactory creates a load balancer regions data source.
func LoadBalancerRegionsDataSourceFactory() datasource.DataSource {
	return &LoadBalancerRegionsDataSource{}
}

// Metadata sets the data source type name.
func (d *LoadBalancerRegionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_regions"
}

// Schema defines the schema for the load balancer regions data source.
func (d *LoadBalancerRegionsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch available load balancer regions for a domain (GET /load-balancers/{domain}/regions).",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "CDN domain / zone name.",
			},
			"regions": schema.ListNestedAttribute{
				MarkdownDescription: "List of available load balancer regions.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Region identifier.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Region name.",
							Computed:            true,
						},
						"region": schema.StringAttribute{
							MarkdownDescription: "Region code.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *LoadBalancerRegionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches load balancer regions data.
func (d *LoadBalancerRegionsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data LoadBalancerRegionsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := d.client.BuildPath(
		"/cdn/v1/load-balancers/{domain}/regions", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	var raw []models.LoadBalancerRegion

	err := d.client.Get(ctx, path, &raw)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer regions, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	regions := make([]LoadBalancerRegionModel, len(raw))
	for i, region := range raw {
		regions[i] = LoadBalancerRegionModel{
			ID:     types.StringValue(region.ID),
			Name:   types.StringValue(region.Name),
			Region: types.StringValue(region.Region),
		}
	}

	data.Regions = regions

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
