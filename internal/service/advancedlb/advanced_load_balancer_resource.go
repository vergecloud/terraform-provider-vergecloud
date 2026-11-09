package advancedlb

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

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &advancedLoadBalancerResource{}
	_ resource.ResourceWithImportState = &advancedLoadBalancerResource{}
)

// AdvancedLoadBalancerResource manages Advanced load balancer.
func AdvancedLoadBalancerResource() resource.Resource {
	return &advancedLoadBalancerResource{}
}

type advancedLoadBalancerResource struct {
	client *client.Client
}

type advancedLoadBalancerModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	// TODO(specgen): add the remaining attributes from the SDK model.
}

func (r *advancedLoadBalancerResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer"
}

func (r *advancedLoadBalancerResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Advanced load balancer for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Advanced load balancer identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the Advanced load balancer belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			// TODO(specgen): declare the remaining attributes.
		},
	}
}

func (r *advancedLoadBalancerResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *advancedLoadBalancerResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data advancedLoadBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to create Advanced load balancer: %s", client.SDKError(err, httpResp)))

		return
	}

	created := result.GetData()
	flattenAdvancedLoadBalancer(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data advancedLoadBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersShow(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read Advanced load balancer: %s", sdkErr))

		return
	}

	current := result.GetData()
	flattenAdvancedLoadBalancer(&current, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data advancedLoadBalancerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update Advanced load balancer: %s", client.SDKError(err, httpResp)))

		return
	}

	updated := result.GetData()
	flattenAdvancedLoadBalancer(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data advancedLoadBalancerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersDestroy(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete Advanced load balancer: %s", sdkErr))
	}
}

func (r *advancedLoadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Expected import ID in the form domain_name:id")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// TODO(specgen): replace any with the concrete SDK model and map every field.
func flattenAdvancedLoadBalancer(src any, data *advancedLoadBalancerModel) {
	_ = src
	_ = data
}
