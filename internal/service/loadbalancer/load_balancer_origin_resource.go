package loadbalancer

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &loadBalancerOriginResource{}
	_ resource.ResourceWithImportState = &loadBalancerOriginResource{}
)

// LoadBalancerOriginResource manages an origin of a domain load balancer pool.
func LoadBalancerOriginResource() resource.Resource {
	return &loadBalancerOriginResource{}
}

type loadBalancerOriginResource struct {
	client *client.Client
}

type loadBalancerOriginModel struct {
	ID                 types.String `tfsdk:"id"`
	DomainName         types.String `tfsdk:"domain_name"`
	LoadBalancerID     types.String `tfsdk:"load_balancer_id"`
	LoadBalancerPoolID types.String `tfsdk:"load_balancer_pool_id"`
	Name               types.String `tfsdk:"name"`
	HealthCheckStatus  types.String `tfsdk:"health_check_status"`
	Status             types.Bool   `tfsdk:"status"`
	Address            types.String `tfsdk:"address"`
	Port               types.Int64  `tfsdk:"port"`
	Weight             types.Int64  `tfsdk:"weight"`
	Protocol           types.String `tfsdk:"protocol"`
	HostHeader         types.String `tfsdk:"host_header"`
}

func (r *loadBalancerOriginResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_origin"
}

func (r *loadBalancerOriginResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Origin of a VergeCloud domain load balancer pool.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Origin identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the load balancer belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"load_balancer_pool_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Origin name.",
			},
			"health_check_status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Origin health check status.",
			},
			"status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the origin is enabled.",
			},
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Origin address.",
			},
			"port": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Origin port.",
			},
			"weight": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Origin weight.",
			},
			"protocol": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Origin protocol.",
			},
			"host_header": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Host header sent to the origin.",
			},
		},
	}
}

func (r *loadBalancerOriginResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *loadBalancerOriginResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data loadBalancerOriginModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := expandLoadBalancerOrigin(data)

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsStore(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
		).
		LoadBalancerOriginStore(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to create load balancer origin: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	created := result.GetData()
	flattenLoadBalancerOrigin(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerOriginResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data loadBalancerOriginModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsShow(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer origin: %s", sdkErr),
		)
		return
	}

	current := result.GetData()
	flattenLoadBalancerOrigin(&current, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerOriginResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data loadBalancerOriginModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := expandLoadBalancerOrigin(data)

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
			data.ID.ValueString(),
		).
		LoadBalancerOriginStore(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to update load balancer origin: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	updated := result.GetData()
	flattenLoadBalancerOrigin(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerOriginResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data loadBalancerOriginModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsDestroy(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete load balancer origin: %s", sdkErr),
		)
	}
}

func (r *loadBalancerOriginResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 4 || parts[0] == "" || parts[1] == "" || parts[2] == "" || parts[3] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:load_balancer_id:pool_id:origin_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[1])...)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("load_balancer_pool_id"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[3])...)
}

func expandLoadBalancerOrigin(data loadBalancerOriginModel) cdn.LoadBalancerOriginStore {
	body := cdn.LoadBalancerOriginStore{
		Id:         tfhelper.StringPtr(data.ID),
		Name:       tfhelper.StringPtr(data.Name),
		Status:     data.Status.ValueBool(),
		Address:    data.Address.ValueString(),
		Port:       tfhelper.NullableInt32(data.Port),
		Weight:     tfhelper.Int32(data.Weight),
		Protocol:   stringOrDefault(data.Protocol, "auto"),
		HostHeader: tfhelper.StringPtr(data.HostHeader),
	}

	return body
}

func flattenLoadBalancerOrigin(origin *cdn.LoadBalancerOrigin, data *loadBalancerOriginModel) {
	if origin == nil {
		return
	}

	data.ID = tfhelper.StringValue(origin.Id)
	data.Name = tfhelper.StringValue(origin.Name)
	data.HealthCheckStatus = tfhelper.StringValue(origin.HealthCheckStatus)
	data.Status = tfhelper.BoolValue(origin.Status)
	data.Address = tfhelper.StringValue(origin.Address)
	data.Port = tfhelper.NullableInt32Value(origin.Port)
	data.Weight = tfhelper.Int32Value(origin.Weight)
	data.Protocol = tfhelper.StringValue(origin.Protocol)
	data.HostHeader = tfhelper.StringValue(origin.HostHeader)
}
