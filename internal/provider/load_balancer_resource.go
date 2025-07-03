package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &LoadBalancerResource{}
var _ resource.ResourceWithImportState = &LoadBalancerResource{}

func NewLoadBalancerResource() resource.Resource {
	return &LoadBalancerResource{}
}

// LoadBalancerResource defines the resource implementation.
type LoadBalancerResource struct {
	client *client.Client
}

// LoadBalancerResourceModel describes the resource data model.
type LoadBalancerResourceModel struct {
	ID          types.String                      `tfsdk:"id"`
	DomainName  types.String                      `tfsdk:"domain_name"`
	Name        types.String                      `tfsdk:"name"`
	Description types.String                      `tfsdk:"description"`
	Enabled     types.Bool                        `tfsdk:"enabled"`
	Origins     []LoadBalancerOriginModel         `tfsdk:"origins"`
	HealthCheck *LoadBalancerHealthCheckModel     `tfsdk:"health_check"`
	Region      types.String                      `tfsdk:"region"`
}

type LoadBalancerOriginModel struct {
	Name    types.String `tfsdk:"name"`
	Address types.String `tfsdk:"address"`
	Weight  types.Int64  `tfsdk:"weight"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

type LoadBalancerHealthCheckModel struct {
	Enabled  types.Bool  `tfsdk:"enabled"`
	Path     types.String `tfsdk:"path"`
	Interval types.Int64  `tfsdk:"interval"`
	Timeout  types.Int64  `tfsdk:"timeout"`
	Retries  types.Int64  `tfsdk:"retries"`
}

func (r *LoadBalancerResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer"
}

func (r *LoadBalancerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Load balancer resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Load balancer identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Load balancer description",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the load balancer is enabled",
			},
			"region": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Load balancer region",
			},
		},

		Blocks: map[string]schema.Block{
			"origins": schema.ListNestedBlock{
				MarkdownDescription: "Origin servers for the load balancer",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Origin name",
						},
						"address": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Origin server address",
						},
						"weight": schema.Int64Attribute{
							Optional:            true,
							Computed:            true,
							Default:             int64default.StaticInt64(1),
							MarkdownDescription: "Origin weight for load balancing",
						},
						"enabled": schema.BoolAttribute{
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(true),
							MarkdownDescription: "Whether the origin is enabled",
						},
					},
				},
			},
			"health_check": schema.SingleNestedBlock{
				MarkdownDescription: "Health check configuration",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(false),
						MarkdownDescription: "Whether health checks are enabled",
					},
					"path": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Health check path",
					},
					"interval": schema.Int64Attribute{
						Optional:            true,
						Computed:            true,
						Default:             int64default.StaticInt64(30),
						MarkdownDescription: "Health check interval in seconds",
					},
					"timeout": schema.Int64Attribute{
						Optional:            true,
						Computed:            true,
						Default:             int64default.StaticInt64(5),
						MarkdownDescription: "Health check timeout in seconds",
					},
					"retries": schema.Int64Attribute{
						Optional:            true,
						Computed:            true,
						Default:             int64default.StaticInt64(3),
						MarkdownDescription: "Number of health check retries",
					},
				},
			},
		},
	}
}

func (r *LoadBalancerResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *LoadBalancerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data LoadBalancerResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert origins
	var origins []models.LoadBalancerOrigin
	for _, origin := range data.Origins {
		origins = append(origins, models.LoadBalancerOrigin{
			Name:    origin.Name.ValueString(),
			Address: origin.Address.ValueString(),
			Weight:  int(origin.Weight.ValueInt64()),
			Enabled: origin.Enabled.ValueBool(),
		})
	}

	// Convert health check
	var healthCheck *models.LoadBalancerHealthCheck
	if data.HealthCheck != nil {
		healthCheck = &models.LoadBalancerHealthCheck{
			Enabled:  data.HealthCheck.Enabled.ValueBool(),
			Path:     data.HealthCheck.Path.ValueString(),
			Interval: int(data.HealthCheck.Interval.ValueInt64()),
			Timeout:  int(data.HealthCheck.Timeout.ValueInt64()),
			Retries:  int(data.HealthCheck.Retries.ValueInt64()),
		}
	}

	// Create API request
	createReq := models.CreateLoadBalancerRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Enabled:     data.Enabled.ValueBool(),
		Origins:     origins,
		HealthCheck: healthCheck,
		Region:      data.Region.ValueString(),
	}

	// Call API
	var loadBalancer models.LoadBalancer
	path := r.client.BuildPath("/v1/load-balancers/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &loadBalancer)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create load balancer, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapLoadBalancerToModel(ctx, &loadBalancer, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LoadBalancerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data LoadBalancerResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get load balancer from API
	var loadBalancer models.LoadBalancer
	path := r.client.BuildPath("/v1/load-balancers/{domain}/{load_balancer_id}", map[string]string{
		"domain":            data.DomainName.ValueString(),
		"load_balancer_id": data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &loadBalancer)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read load balancer, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapLoadBalancerToModel(ctx, &loadBalancer, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LoadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data LoadBalancerResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert origins
	var origins []models.LoadBalancerOrigin
	for _, origin := range data.Origins {
		origins = append(origins, models.LoadBalancerOrigin{
			Name:    origin.Name.ValueString(),
			Address: origin.Address.ValueString(),
			Weight:  int(origin.Weight.ValueInt64()),
			Enabled: origin.Enabled.ValueBool(),
		})
	}

	// Convert health check
	var healthCheck *models.LoadBalancerHealthCheck
	if data.HealthCheck != nil {
		healthCheck = &models.LoadBalancerHealthCheck{
			Enabled:  data.HealthCheck.Enabled.ValueBool(),
			Path:     data.HealthCheck.Path.ValueString(),
			Interval: int(data.HealthCheck.Interval.ValueInt64()),
			Timeout:  int(data.HealthCheck.Timeout.ValueInt64()),
			Retries:  int(data.HealthCheck.Retries.ValueInt64()),
		}
	}

	// Create API request
	enabled := data.Enabled.ValueBool()
	updateReq := models.UpdateLoadBalancerRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Enabled:     &enabled,
		Origins:     origins,
		HealthCheck: healthCheck,
		Region:      data.Region.ValueString(),
	}

	// Call API
	var loadBalancer models.LoadBalancer
	path := r.client.BuildPath("/v1/load-balancers/{domain}/{load_balancer_id}", map[string]string{
		"domain":            data.DomainName.ValueString(),
		"load_balancer_id": data.ID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &loadBalancer)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update load balancer, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapLoadBalancerToModel(ctx, &loadBalancer, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LoadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data LoadBalancerResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete load balancer via API
	path := r.client.BuildPath("/v1/load-balancers/{domain}/{load_balancer_id}", map[string]string{
		"domain":            data.DomainName.ValueString(),
		"load_balancer_id": data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete load balancer, got error: %s", err))
		return
	}
}

func (r *LoadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: domain_name:load_balancer_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:load_balancer_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapLoadBalancerToModel maps a LoadBalancer API response to the Terraform model
func (r *LoadBalancerResource) mapLoadBalancerToModel(ctx context.Context, lb *models.LoadBalancer, data *LoadBalancerResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(lb.ID)
	data.Name = types.StringValue(lb.Name)
	data.Description = types.StringValue(lb.Description)
	data.Enabled = types.BoolValue(lb.Enabled)
	data.Region = types.StringValue(lb.Region)

	// Map origins
	data.Origins = make([]LoadBalancerOriginModel, len(lb.Origins))
	for i, origin := range lb.Origins {
		data.Origins[i] = LoadBalancerOriginModel{
			Name:    types.StringValue(origin.Name),
			Address: types.StringValue(origin.Address),
			Weight:  types.Int64Value(int64(origin.Weight)),
			Enabled: types.BoolValue(origin.Enabled),
		}
	}

	// Map health check
	if lb.HealthCheck != nil {
		data.HealthCheck = &LoadBalancerHealthCheckModel{
			Enabled:  types.BoolValue(lb.HealthCheck.Enabled),
			Path:     types.StringValue(lb.HealthCheck.Path),
			Interval: types.Int64Value(int64(lb.HealthCheck.Interval)),
			Timeout:  types.Int64Value(int64(lb.HealthCheck.Timeout)),
			Retries:  types.Int64Value(int64(lb.HealthCheck.Retries)),
		}
	}
}
