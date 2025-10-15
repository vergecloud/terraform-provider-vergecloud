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

// LoadBalancerRegionsDataSource provides access to available load balancer regions.
type LoadBalancerRegionsDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
}

// LoadBalancerRegionsDataSourceModel describes the data source data model.
type LoadBalancerRegionsDataSourceModel struct {
	Regions []LoadBalancerRegionModel `tfsdk:"regions"`
}

// LoadBalancerRegionModel describes a load balancer region in the data source.
type LoadBalancerRegionModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Region types.String `tfsdk:"region"`
}

// NewLoadBalancerRegionsDataSource creates a new load balancer regions data source.
func NewLoadBalancerRegionsDataSource() datasource.DataSource {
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
		MarkdownDescription: "Fetch available load balancer regions.",
		Attributes: map[string]schema.Attribute{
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
func (d *LoadBalancerRegionsDataSource) Configure(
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

// Read fetches load balancer regions data.
func (d *LoadBalancerRegionsDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoint for Load Balancer Regions is finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Load Balancer Regions Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
