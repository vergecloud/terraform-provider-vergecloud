// Package advancedlb implements VergeCloud advanced load balancer Terraform types.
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
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &advancedLoadBalancerResource{}
	_ resource.ResourceWithImportState = &advancedLoadBalancerResource{}
)

// AdvancedLoadBalancerResource manages a domain advanced load balancer.
func AdvancedLoadBalancerResource() resource.Resource {
	return &advancedLoadBalancerResource{}
}

type advancedLoadBalancerResource struct {
	client *client.Client
}

type advancedLoadBalancerModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	SteeringMode   types.String `tfsdk:"steering_mode"`
	AnswerMode     types.String `tfsdk:"answer_mode"`
	RecordType     types.String `tfsdk:"record_type"`
	FallbackPoolID types.String `tfsdk:"fallback_pool_id"`
	Records        types.String `tfsdk:"records"`
	Pools          types.String `tfsdk:"pools"`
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
				MarkdownDescription: "Domain the advanced load balancer belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free-form description.",
			},
			"steering_mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool steering mode.",
			},
			"answer_mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "DNS answer mode.",
			},
			"record_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "DNS record family for every managed record and origin.",
			},
			"fallback_pool_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier of the designated fallback pool.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"records": tfhelper.JSONAttribute("Managed DNS records."),
			"pools":   tfhelper.JSONAttribute("Pools with their origins."),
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

	write, err := expandAdvancedLoadBalancer(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		AdvancedLoadBalancerWrite(write).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to create advanced load balancer: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	detail := result.GetData()
	flattenAdvancedLoadBalancer(&detail, &data)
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
		AdvancedLoadBalancersShow(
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
			fmt.Sprintf("Unable to read advanced load balancer: %s", sdkErr),
		)
		return
	}

	detail := result.GetData()
	flattenAdvancedLoadBalancer(&detail, &data)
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

	write, err := expandAdvancedLoadBalancer(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		AdvancedLoadBalancerWrite(write).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to update advanced load balancer: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	detail := result.GetData()
	flattenAdvancedLoadBalancer(&detail, &data)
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
		AdvancedLoadBalancersDestroy(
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
			fmt.Sprintf("Unable to delete advanced load balancer: %s", sdkErr),
		)
	}
}

func (r *advancedLoadBalancerResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:advanced_load_balancer_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func expandAdvancedLoadBalancer(
	data advancedLoadBalancerModel,
) (cdn.AdvancedLoadBalancerWrite, error) {
	write := cdn.AdvancedLoadBalancerWrite{
		Name:         data.Name.ValueString(),
		SteeringMode: data.SteeringMode.ValueString(),
		AnswerMode:   data.AnswerMode.ValueString(),
		RecordType:   data.RecordType.ValueString(),
	}

	if description := tfhelper.StringPtr(data.Description); description != nil {
		write.Description = *cdn.NewNullableString(description)
	}

	if err := tfhelper.UnmarshalJSON(data.Records, &write.Records); err != nil {
		return write, err
	}

	if err := tfhelper.UnmarshalJSON(data.Pools, &write.Pools); err != nil {
		return write, err
	}

	return write, nil
}

func flattenAdvancedLoadBalancer(
	lb *cdn.AdvancedLoadBalancerDetail,
	data *advancedLoadBalancerModel,
) {
	if lb == nil {
		return
	}

	data.ID = tfhelper.StringValue(lb.Id)
	data.Name = tfhelper.StringValue(lb.Name)
	data.Description = tfhelper.NullableStringValue(lb.Description)
	data.SteeringMode = tfhelper.StringValue(lb.SteeringMode)
	data.AnswerMode = tfhelper.StringValue(lb.AnswerMode)
	data.RecordType = tfhelper.StringValue(lb.RecordType)
	data.FallbackPoolID = tfhelper.NullableStringValue(lb.FallbackPoolId)
	data.Records = tfhelper.JSONStringOrNull(lb.Records)
	data.Pools = tfhelper.JSONStringOrNull(lb.Pools)
}
