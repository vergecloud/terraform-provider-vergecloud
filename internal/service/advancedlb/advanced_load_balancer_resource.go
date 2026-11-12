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
	_ resource.Resource                = &advancedLoadBalancerResource{}
	_ resource.ResourceWithImportState = &advancedLoadBalancerResource{}
)

func AdvancedLoadBalancerResource() resource.Resource {
	return &advancedLoadBalancerResource{}
}

type advancedLoadBalancerResource struct {
	client *client.Client
}

type AdvancedLoadBalancerResourceModel struct {
	DomainName   types.String `tfsdk:"domain_name"`
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	RecordType   types.String `tfsdk:"record_type"`
	SteeringMode types.String `tfsdk:"steering_mode"`
	AnswerMode   types.String `tfsdk:"answer_mode"`
}

func (r *advancedLoadBalancerResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer"
}

func (r *advancedLoadBalancerResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an Advanced Load Balancer for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name (immutable)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Load balancer ID",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Load balancer description",
			},
			"record_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Record type (A, AAAA, CNAME)",
			},
			"steering_mode": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Steering mode",
			},
			"answer_mode": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Answer mode",
			},
		},
	}
}

func (r *advancedLoadBalancerResource) Configure(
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

func (r *advancedLoadBalancerResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data AdvancedLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	alb := buildAdvancedLoadBalancerSDK(&data)

	result, _, err := r.client.SDK().
		AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersStore(ctx, domain).
		AdvancedLoadBalancerWrite(*alb).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating advanced load balancer",
			fmt.Sprintf("Could not create ALB: %s", err.Error()),
		)
		return
	}

	mapAdvancedLoadBalancerModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data AdvancedLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	result, _, err := r.client.SDK().
		AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersShow(ctx, domain, id).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading advanced load balancer",
			fmt.Sprintf("Could not read ALB: %s", err.Error()),
		)
		return
	}

	mapAdvancedLoadBalancerModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data AdvancedLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	alb := buildAdvancedLoadBalancerSDK(&data)
	result, _, err := r.client.SDK().
		AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersUpdate(ctx, domain, id).
		AdvancedLoadBalancerWrite(*alb).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating advanced load balancer",
			fmt.Sprintf("Could not update ALB: %s", err.Error()),
		)
		return
	}

	mapAdvancedLoadBalancerModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data AdvancedLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	_, _, err := r.client.SDK().
		AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersDestroy(ctx, domain, id).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting advanced load balancer",
			fmt.Sprintf("Could not delete ALB: %s", err.Error()),
		)
		return
	}
}

func (r *advancedLoadBalancerResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// mapAdvancedLoadBalancerModelFromSDK maps SDK response to Terraform model
func mapAdvancedLoadBalancerModelFromSDK(
	result *cdn.AdvancedLoadBalancerDetail,
	data *AdvancedLoadBalancerResourceModel,
) {
	if result == nil {
		return
	}
	if result.Id != nil {
		data.ID = types.StringValue(*result.Id)
	}
	if result.Name != nil {
		data.Name = types.StringValue(*result.Name)
	}
	if result.Description.Get() != nil {
		data.Description = types.StringValue(*result.Description.Get())
	}
	if result.RecordType != nil {
		data.RecordType = types.StringValue(*result.RecordType)
	}
	if result.SteeringMode != nil {
		data.SteeringMode = types.StringValue(*result.SteeringMode)
	}
	if result.AnswerMode != nil {
		data.AnswerMode = types.StringValue(*result.AnswerMode)
	}
}

// buildAdvancedLoadBalancerSDK builds SDK model from Terraform data
func buildAdvancedLoadBalancerSDK(
	data *AdvancedLoadBalancerResourceModel,
) *cdn.AdvancedLoadBalancerWrite {
	alb := cdn.NewAdvancedLoadBalancerWriteWithDefaults()

	if !data.Name.IsNull() {
		alb.SetName(data.Name.ValueString())
	}
	if !data.Description.IsNull() {
		alb.SetDescription(data.Description.ValueString())
	}
	if !data.RecordType.IsNull() {
		alb.SetRecordType(data.RecordType.ValueString())
	}
	if !data.SteeringMode.IsNull() {
		alb.SetSteeringMode(data.SteeringMode.ValueString())
	}
	if !data.AnswerMode.IsNull() {
		alb.SetAnswerMode(data.AnswerMode.ValueString())
	}

	return alb
}
