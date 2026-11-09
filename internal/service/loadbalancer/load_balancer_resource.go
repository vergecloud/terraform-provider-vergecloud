// Package loadbalancer implements VergeCloud load balancing Terraform types.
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
	_ resource.Resource                = &loadBalancerResource{}
	_ resource.ResourceWithImportState = &loadBalancerResource{}
)

// LoadBalancerResource manages a domain load balancer.
func LoadBalancerResource() resource.Resource {
	return &loadBalancerResource{}
}

type loadBalancerResource struct {
	client *client.Client
}

type loadBalancerModel struct {
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Status      types.Bool   `tfsdk:"status"`
	Method      types.String `tfsdk:"method"`
	TimeSlice   types.String `tfsdk:"time_slice"`
	Pools       types.String `tfsdk:"pools"`
}

func (r *loadBalancerResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer"
}

func (r *loadBalancerResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Load balancer for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Load balancer identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the load balancer belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Free-form description.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the load balancer is enabled.",
			},
			"method": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancing method.",
			},
			"time_slice": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Time slice used by the cluster_rr method.",
			},
			"pools": tfhelper.JSONAttribute(
				"Load balancer pools, see the VergeCloud API reference.",
			),
		},
	}
}

func (r *loadBalancerResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *loadBalancerResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data loadBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := cdn.LoadBalancerStore{
		Name:      data.Name.ValueString(),
		Status:    data.Status.ValueBool(),
		Method:    data.Method.ValueString(),
		TimeSlice: tfhelper.StringPtr(data.TimeSlice),
	}
	body.Description = tfhelper.StringPtr(data.Description)

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		LoadBalancerStore(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create load balancer: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenLoadBalancer(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data loadBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersShow(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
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
			fmt.Sprintf("Unable to read load balancer: %s", sdkErr),
		)
		return
	}

	current := result.GetData()
	flattenLoadBalancer(&current, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data loadBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := cdn.LoadBalancer{
		Id:          tfhelper.StringPtr(data.ID),
		Name:        tfhelper.StringPtr(data.Name),
		Description: tfhelper.StringPtr(data.Description),
		Status:      tfhelper.BoolPtr(data.Status),
		Method:      tfhelper.StringPtr(data.Method),
		TimeSlice:   tfhelper.StringPtr(data.TimeSlice),
	}

	if !data.Pools.IsNull() && !data.Pools.IsUnknown() {
		var pools []cdn.LoadBalancerPool
		if err := tfhelper.UnmarshalJSON(data.Pools, &pools); err != nil {
			resp.Diagnostics.AddError("Invalid Configuration", err.Error())
			return
		}

		body.Pools = pools
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		LoadBalancer(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update load balancer: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenLoadBalancer(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data loadBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersDestroy(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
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
			fmt.Sprintf("Unable to delete load balancer: %s", sdkErr),
		)
	}
}

func (r *loadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:load_balancer_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func flattenLoadBalancer(loadBalancer *cdn.LoadBalancer, data *loadBalancerModel) {
	if loadBalancer == nil {
		return
	}

	data.ID = tfhelper.StringValue(loadBalancer.Id)
	data.Name = tfhelper.StringValue(loadBalancer.Name)
	data.Description = tfhelper.StringValue(loadBalancer.Description)
	data.Status = tfhelper.BoolValue(loadBalancer.Status)
	data.Method = tfhelper.StringValue(loadBalancer.Method)
	data.TimeSlice = tfhelper.StringValue(loadBalancer.TimeSlice)
	data.Pools = tfhelper.JSONStringOrNull(loadBalancer.Pools)
}
