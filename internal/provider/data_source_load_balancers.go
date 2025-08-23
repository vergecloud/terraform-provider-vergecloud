// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// LoadBalancersDataSource provides access to load balancers for a domain.
type LoadBalancersDataSource struct {
	client *client.Client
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

// Read fetches load balancers data.
func (d *LoadBalancersDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data LoadBalancersDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/load-balancers/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get load balancers
	var apiResponse struct {
		Body []models.LoadBalancer `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancers, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	loadBalancers := make([]LoadBalancerModel, len(apiResponse.Body))
	for i, lb := range apiResponse.Body {
		// Convert health check to object
		var healthCheckObj types.Object
		if lb.HealthCheck != nil {
			healthCheckAttrs := map[string]attr.Value{
				"path":     types.StringValue(lb.HealthCheck.Path),
				"interval": types.Int64Value(int64(lb.HealthCheck.Interval)),
				"timeout":  types.Int64Value(int64(lb.HealthCheck.Timeout)),
				"retries":  types.Int64Value(int64(lb.HealthCheck.Retries)),
				"enabled":  types.BoolValue(lb.HealthCheck.Enabled),
			}

			healthCheckObjectType := types.ObjectType{
				AttrTypes: map[string]attr.Type{
					"path":     types.StringType,
					"interval": types.Int64Type,
					"timeout":  types.Int64Type,
					"retries":  types.Int64Type,
					"enabled":  types.BoolType,
				},
			}

			healthCheckObjValue, diags := types.ObjectValue(healthCheckObjectType.AttrTypes, healthCheckAttrs)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			healthCheckObj = healthCheckObjValue
		} else {
			healthCheckObj = types.ObjectNull(map[string]attr.Type{
				"path":     types.StringType,
				"interval": types.Int64Type,
				"timeout":  types.Int64Type,
				"retries":  types.Int64Type,
				"enabled":  types.BoolType,
			})
		}

		// Convert origins to list
		origins := make([]map[string]attr.Value, len(lb.Origins))
		for j, origin := range lb.Origins {
			origins[j] = map[string]attr.Value{
				"name":    types.StringValue(origin.Name),
				"address": types.StringValue(origin.Address),
				"weight":  types.Int64Value(int64(origin.Weight)),
				"enabled": types.BoolValue(origin.Enabled),
			}
		}

		originObjectType := types.ObjectType{
			AttrTypes: map[string]attr.Type{
				"name":    types.StringType,
				"address": types.StringType,
				"weight":  types.Int64Type,
				"enabled": types.BoolType,
			},
		}

		originsList, diags := types.ListValueFrom(ctx, originObjectType, origins)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		loadBalancers[i] = LoadBalancerModel{
			ID:          types.StringValue(lb.ID),
			Name:        types.StringValue(lb.Name),
			Description: types.StringValue(lb.Description),
			Region:      types.StringValue(lb.Region),
			Enabled:     types.BoolValue(lb.Enabled),
			HealthCheck: healthCheckObj,
			Origins:     originsList,
		}
	}

	data.LoadBalancers = loadBalancers

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
