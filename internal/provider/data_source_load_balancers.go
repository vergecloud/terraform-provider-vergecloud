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

// LoadBalancersDataSource provides access to load balancers for a domain.
type LoadBalancersDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
}

// LoadBalancersDataSourceModel describes the data source data model.
type LoadBalancersDataSourceModel struct {
	DomainName    types.String        `tfsdk:"domain_name"`
	LoadBalancers []LoadBalancerModel `tfsdk:"load_balancers"`
}

// LoadBalancerModel describes a load balancer in the data source.
type LoadBalancerModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Region      types.String `tfsdk:"region"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	HealthCheck types.Object `tfsdk:"health_check"`
	Origins     types.List   `tfsdk:"origins"`
}

// NewLoadBalancersDataSource creates a new load balancers data source.
func NewLoadBalancersDataSource() datasource.DataSource {
	return &LoadBalancersDataSource{}
}

// Metadata sets the data source type name.
func (d *LoadBalancersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancers"
}

// Schema defines the schema for the load balancers data source.
func (d *LoadBalancersDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch load balancers for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch load balancers for.",
				Required:            true,
			},
			"load_balancers": schema.ListNestedAttribute{
				MarkdownDescription: "List of load balancers.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Load balancer identifier.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the load balancer.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Description of the load balancer.",
							Computed:            true,
						},
						"region": schema.StringAttribute{
							MarkdownDescription: "Region of the load balancer.",
							Computed:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the load balancer is enabled.",
							Computed:            true,
						},
						"health_check": schema.SingleNestedAttribute{
							MarkdownDescription: "Health check configuration.",
							Computed:            true,
							Attributes: map[string]schema.Attribute{
								"path": schema.StringAttribute{
									MarkdownDescription: "Health check path.",
									Computed:            true,
								},
								"interval": schema.Int64Attribute{
									MarkdownDescription: "Health check interval in seconds.",
									Computed:            true,
								},
								"timeout": schema.Int64Attribute{
									MarkdownDescription: "Health check timeout in seconds.",
									Computed:            true,
								},
								"retries": schema.Int64Attribute{
									MarkdownDescription: "Number of health check retries.",
									Computed:            true,
								},
								"enabled": schema.BoolAttribute{
									MarkdownDescription: "Whether health check is enabled.",
									Computed:            true,
								},
							},
						},
						"origins": schema.ListNestedAttribute{
							MarkdownDescription: "List of origin servers.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										MarkdownDescription: "Origin server name.",
										Computed:            true,
									},
									"address": schema.StringAttribute{
										MarkdownDescription: "Origin server address.",
										Computed:            true,
									},
									"weight": schema.Int64Attribute{
										MarkdownDescription: "Origin server weight.",
										Computed:            true,
									},
									"enabled": schema.BoolAttribute{
										MarkdownDescription: "Whether the origin server is enabled.",
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *LoadBalancersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches load balancers data.
func (d *LoadBalancersDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Read of Load Balancers via vergecloud-go SDK is pending migration.
	// Once the SDK provides the corresponding endpoints and models, this will be implemented.
	resp.Diagnostics.AddError(
		"Load Balancers Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
