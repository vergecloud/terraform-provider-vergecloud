package health_check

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
	_ resource.Resource                = &activeHealthCheckResource{}
	_ resource.ResourceWithImportState = &activeHealthCheckResource{}
)

// mapHealthCheckModelFromSDK maps SDK response to Terraform model
func mapHealthCheckModelFromSDK(result *cdn.HealthCheckView, data *ActiveHealthCheckResourceModel) {
	if result == nil {
		return
	}
	if result.Id != nil {
		data.ID = types.StringValue(*result.Id)
	}
	if result.Name != nil {
		data.Name = types.StringValue(*result.Name)
	}
	if result.Description != nil {
		data.Description = types.StringValue(*result.Description)
	}
	if result.Origin != nil {
		data.Origin = types.StringValue(*result.Origin)
	}
	if result.OriginType != nil {
		data.OriginType = types.StringValue(*result.OriginType)
	}
	if result.Interval != nil {
		data.Interval = types.Int32Value(*result.Interval)
	}
	if result.Threshold != nil {
		data.Threshold = types.Int32Value(*result.Threshold)
	}
	if result.Type != nil {
		data.Type = types.StringValue(*result.Type)
	}
	if result.Status != nil {
		data.Status = types.BoolValue(*result.Status)
	}
	if result.Retries != nil {
		data.Retries = types.Int32Value(*result.Retries)
	}
}

// buildHealthCheckSDK builds SDK model from Terraform data
func buildHealthCheckSDK(data *ActiveHealthCheckResourceModel) *cdn.HealthCheck {
	hc := cdn.NewHealthCheckWithDefaults()

	if !data.Name.IsNull() {
		hc.SetName(data.Name.ValueString())
	}
	if !data.Origin.IsNull() {
		hc.SetOrigin(data.Origin.ValueString())
	}
	if !data.OriginType.IsNull() {
		hc.SetOriginType(data.OriginType.ValueString())
	}
	if !data.Type.IsNull() {
		hc.SetType(data.Type.ValueString())
	}
	if !data.Description.IsNull() {
		hc.SetDescription(data.Description.ValueString())
	}
	if !data.Interval.IsNull() {
		hc.SetInterval(data.Interval.ValueInt32())
	}
	if !data.Threshold.IsNull() {
		hc.SetThreshold(data.Threshold.ValueInt32())
	}
	if !data.Status.IsNull() {
		hc.SetStatus(data.Status.ValueBool())
	}
	if !data.Retries.IsNull() {
		hc.SetRetries(data.Retries.ValueInt32())
	}

	return hc
}

func ActiveHealthCheckResource() resource.Resource {
	return &activeHealthCheckResource{}
}

type activeHealthCheckResource struct {
	client *client.Client
}

type ActiveHealthCheckResourceModel struct {
	DomainName  types.String `tfsdk:"domain_name"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Origin      types.String `tfsdk:"origin"`
	OriginType  types.String `tfsdk:"origin_type"`
	Interval    types.Int32  `tfsdk:"interval"`
	Threshold   types.Int32  `tfsdk:"threshold"`
	Type        types.String `tfsdk:"type"`
	Status      types.Bool   `tfsdk:"status"`
	Retries     types.Int32  `tfsdk:"retries"`
}

func (r *activeHealthCheckResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_active_health_check"
}

func (r *activeHealthCheckResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an active health check for a domain",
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
				MarkdownDescription: "Health check ID",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Health check description",
			},
			"origin": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Origin IP, hostname, or record ID",
			},
			"origin_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Origin type: upstream or record_id",
			},
			"interval": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "Check interval in milliseconds (default: 60000)",
			},
			"threshold": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "Failure threshold (default: 3)",
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check type: ICMP, TCP, HTTP, HTTPS, etc.",
			},
			"status": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Health check enabled (default: true)",
			},
			"retries": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "Number of retries on timeout (default: 2)",
			},
		},
	}
}

func (r *activeHealthCheckResource) Configure(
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

func (r *activeHealthCheckResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data ActiveHealthCheckResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	hc := buildHealthCheckSDK(&data)

	result, _, err := r.client.SDK().
		ActiveHealthCheckAPI.
		ActiveHealthCheckStore(ctx, domain).
		HealthCheck(*hc).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating health check",
			fmt.Sprintf("Could not create health check: %s", err.Error()),
		)
		return
	}

	mapHealthCheckModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *activeHealthCheckResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data ActiveHealthCheckResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	result, _, err := r.client.SDK().
		ActiveHealthCheckAPI.
		ActiveHealthCheckShow(ctx, domain, id).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading health check",
			fmt.Sprintf("Could not read health check: %s", err.Error()),
		)
		return
	}

	mapHealthCheckModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *activeHealthCheckResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data ActiveHealthCheckResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	hc := buildHealthCheckSDK(&data)
	result, _, err := r.client.SDK().
		ActiveHealthCheckAPI.
		ActiveHealthCheckUpdate(ctx, domain, id).
		HealthCheck(*hc).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating health check",
			fmt.Sprintf("Could not update health check: %s", err.Error()),
		)
		return
	}

	mapHealthCheckModelFromSDK(result.Data, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *activeHealthCheckResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data ActiveHealthCheckResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	_, _, err := r.client.SDK().
		ActiveHealthCheckAPI.
		ActiveHealthCheckDestroy(ctx, domain, id).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting health check",
			fmt.Sprintf("Could not delete health check: %s", err.Error()),
		)
		return
	}
}

func (r *activeHealthCheckResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:health_check_id
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
