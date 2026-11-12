package advancedlb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var (
	_ resource.Resource                = &poolResource{}
	_ resource.ResourceWithImportState = &poolResource{}
)

func PoolResource() resource.Resource {
	return &poolResource{}
}

type poolResource struct {
	client *client.Client
}

type PoolResourceModel struct {
	DomainName             types.String `tfsdk:"domain_name"`
	AdvancedLoadBalancerID types.String `tfsdk:"advanced_load_balancer_id"`
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	BalancingAlgorithm     types.String `tfsdk:"balancing_algorithm"`
	HealthCheckThreshold   types.Int32  `tfsdk:"health_check_threshold"`
	HealthCheckInterval    types.Int32  `tfsdk:"health_check_interval"`
}

func (r *poolResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_pool"
}

func (r *poolResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a pool for an Advanced Load Balancer",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name (immutable)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced Load Balancer ID (immutable)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pool ID",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Pool description",
			},
			"balancing_algorithm": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Load balancing algorithm (round_robin, least_connections)",
			},
			"health_check_threshold": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "Health check failure threshold",
			},
			"health_check_interval": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "Health check interval in milliseconds",
			},
		},
	}
}

func (r *poolResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected resource configuration type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	r.client = client
}

func (r *poolResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_ = buildPoolSDK(&data)

	// Note: Pool creation is through ALB update endpoint; stub for now
	resp.Diagnostics.AddError(
		"Not Implemented",
		"Pool creation requires updating parent ALB with nested pool data",
	)
}

func (r *poolResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Pool read not yet implemented",
	)
}

func (r *poolResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Pool update not yet implemented",
	)
}

func (r *poolResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Pool deletion not yet implemented",
	)
}

func (r *poolResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// buildPoolSDK builds SDK model from Terraform data
func buildPoolSDK(data *PoolResourceModel) *cdn.AdvancedLoadBalancerPoolWrite {
	pool := cdn.NewAdvancedLoadBalancerPoolWriteWithDefaults()

	if !data.Name.IsNull() {
		pool.SetName(data.Name.ValueString())
	}
	if !data.Description.IsNull() {
		pool.SetDescription(data.Description.ValueString())
	}
	// ponytail: BalancingAlgorithm not yet supported in pool SDK; add when API supports it

	return pool
}
