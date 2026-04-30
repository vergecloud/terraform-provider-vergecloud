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

// Load balancer configuration constants.
const (
	// DefaultLBHealthCheckInterval is the default health check interval for load balancers.
	DefaultLBHealthCheckInterval = 30
	// DefaultLBHealthCheckTimeout is the default health check timeout for load balancers.
	DefaultLBHealthCheckTimeout = 5
	// DefaultLBHealthCheckRetries is the default health check retries for load balancers.
	DefaultLBHealthCheckRetries = 3
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &LoadBalancerResource{}
	_ resource.ResourceWithImportState = &LoadBalancerResource{}
)

// LoadBalancerResourceFactory creates a load balancer resource.
func LoadBalancerResourceFactory() resource.Resource {
	return &LoadBalancerResource{}
}

// LoadBalancerResource defines the resource implementation.
type LoadBalancerResource struct {
	client *client.Client
}

// LoadBalancerResourceModel describes the resource data model.
type LoadBalancerResourceModel struct {
	HealthCheck *LoadBalancerHealthCheckModel `tfsdk:"health_check"`
	ID          types.String                  `tfsdk:"id"`
	DomainName  types.String                  `tfsdk:"domain_name"`
	Name        types.String                  `tfsdk:"name"`
	Description types.String                  `tfsdk:"description"`
	Region      types.String                  `tfsdk:"region"`
	Origins     []LoadBalancerOriginModel     `tfsdk:"origins"`
	Enabled     types.Bool                    `tfsdk:"enabled"`
}

// LoadBalancerOriginModel describes the origin model.
type LoadBalancerOriginModel struct {
	Name    types.String `tfsdk:"name"`
	Address types.String `tfsdk:"address"`
	Weight  types.Int64  `tfsdk:"weight"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

// LoadBalancerHealthCheckModel describes the health check model.
type LoadBalancerHealthCheckModel struct {
	Path     types.String `tfsdk:"path"`
	Interval types.Int64  `tfsdk:"interval"`
	Timeout  types.Int64  `tfsdk:"timeout"`
	Retries  types.Int64  `tfsdk:"retries"`
	Enabled  types.Bool   `tfsdk:"enabled"`
}

// Metadata returns the metadata for the load balancer resource.
func (r *LoadBalancerResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer"
}

// Schema returns the schema for the load balancer resource.
func (r *LoadBalancerResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Load balancer resource for VergeCloud CDN",
		Attributes:          r.buildLoadBalancerAttributes(),
		Blocks:              r.buildLoadBalancerBlocks(),
	}
}

// Configure configures the load balancer resource.
func (r *LoadBalancerResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

// Create creates a load balancer in the API.
func (r *LoadBalancerResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data LoadBalancerResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert origins
	origins := make([]models.LoadBalancerOrigin, 0, len(data.Origins))
	for _, origin := range data.Origins {
		origins = append(
			origins, models.LoadBalancerOrigin{
				Name:    origin.Name.ValueString(),
				Address: origin.Address.ValueString(),
				Weight:  int(origin.Weight.ValueInt64()),
				Enabled: origin.Enabled.ValueBool(),
			},
		)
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

	path := r.client.BuildPath(
		"/cdn/v1/load-balancers/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &loadBalancer)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create load balancer, got error: %s", err),
		)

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

// Read reads a load balancer from the API.
func (r *LoadBalancerResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data         LoadBalancerResourceModel
		loadBalancer models.LoadBalancer
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/load-balancers/{domain}/{load_balancer_id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*LoadBalancerResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain":           d.DomainName.ValueString(),
				"load_balancer_id": d.ID.ValueString(),
			}
		},
		ResourceName: "load balancer",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			loadBalancer, ok := apiResponse.(*models.LoadBalancer)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to LoadBalancer model",
				)
				return
			}
			model, ok := data.(*LoadBalancerResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to LoadBalancerResourceModel",
				)
				return
			}
			r.mapLoadBalancerToModel(ctx, loadBalancer, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &loadBalancer)
}

// Update updates a load balancer in the API.
func (r *LoadBalancerResource) Update(
	ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse,
) {
	var data LoadBalancerResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert origins and health check
	origins := r.convertOriginsToAPI(&data)
	healthCheck := r.convertHealthCheckToAPI(&data)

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

	path := r.client.BuildPath(
		"/cdn/v1/load-balancers/{domain}/{load_balancer_id}", map[string]string{
			"domain":           data.DomainName.ValueString(),
			"load_balancer_id": data.ID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &loadBalancer)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update load balancer, got error: %s", err),
		)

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

// Delete deletes a load balancer from the API.
func (r *LoadBalancerResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data LoadBalancerResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete load balancer via API
	path := r.client.BuildPath(
		"/cdn/v1/load-balancers/{domain}/{load_balancer_id}", map[string]string{
			"domain":           data.DomainName.ValueString(),
			"load_balancer_id": data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete load balancer, got error: %s", err),
		)

		return
	}
}

// ImportState imports a load balancer from the API.
func (r *LoadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:load_balancer_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:load_balancer_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapLoadBalancerToModel maps a LoadBalancer API response to the Terraform model.
func (r *LoadBalancerResource) mapLoadBalancerToModel(_ context.Context, lb *models.LoadBalancer,
	data *LoadBalancerResourceModel, _ *diag.Diagnostics,
) {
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

// buildLoadBalancerAttributes creates the main attributes for the load balancer schema.
func (r *LoadBalancerResource) buildLoadBalancerAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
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
	}
}

// buildOriginBlock creates the origins block for the load balancer schema.
func (r *LoadBalancerResource) buildOriginBlock() schema.ListNestedBlock {
	return schema.ListNestedBlock{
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
	}
}

// buildHealthCheckBlock creates the health check block for the load balancer schema.
func (r *LoadBalancerResource) buildHealthCheckBlock() schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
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
				Default:             int64default.StaticInt64(DefaultLBHealthCheckInterval),
				MarkdownDescription: "Health check interval in seconds",
			},
			"timeout": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultLBHealthCheckTimeout),
				MarkdownDescription: "Health check timeout in seconds",
			},
			"retries": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultLBHealthCheckRetries),
				MarkdownDescription: "Number of health check retries",
			},
		},
	}
}

// buildLoadBalancerBlocks creates the nested blocks for the load balancer schema.
func (r *LoadBalancerResource) buildLoadBalancerBlocks() map[string]schema.Block {
	return map[string]schema.Block{
		"origins":      r.buildOriginBlock(),
		"health_check": r.buildHealthCheckBlock(),
	}
}

// convertOriginsToAPI converts Terraform origins to API format.
func (r *LoadBalancerResource) convertOriginsToAPI(
	data *LoadBalancerResourceModel,
) []models.LoadBalancerOrigin {
	origins := make([]models.LoadBalancerOrigin, 0, len(data.Origins))
	for _, origin := range data.Origins {
		origins = append(
			origins, models.LoadBalancerOrigin{
				Name:    origin.Name.ValueString(),
				Address: origin.Address.ValueString(),
				Weight:  int(origin.Weight.ValueInt64()),
				Enabled: origin.Enabled.ValueBool(),
			},
		)
	}

	return origins
}

// convertHealthCheckToAPI converts Terraform health check to API format.
func (r *LoadBalancerResource) convertHealthCheckToAPI(
	data *LoadBalancerResourceModel,
) *models.LoadBalancerHealthCheck {
	if data.HealthCheck == nil {
		return nil
	}

	return &models.LoadBalancerHealthCheck{
		Enabled:  data.HealthCheck.Enabled.ValueBool(),
		Path:     data.HealthCheck.Path.ValueString(),
		Interval: int(data.HealthCheck.Interval.ValueInt64()),
		Timeout:  int(data.HealthCheck.Timeout.ValueInt64()),
		Retries:  int(data.HealthCheck.Retries.ValueInt64()),
	}
}
