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
	_ resource.Resource                = &advancedLoadBalancerHealthCheckResource{}
	_ resource.ResourceWithImportState = &advancedLoadBalancerHealthCheckResource{}
)

// AdvancedLoadBalancerHealthCheckResource manages a pool active health check.
func AdvancedLoadBalancerHealthCheckResource() resource.Resource {
	return &advancedLoadBalancerHealthCheckResource{}
}

type advancedLoadBalancerHealthCheckResource struct {
	client *client.Client
}

type advancedLoadBalancerHealthCheckModel struct {
	ID                 types.String `tfsdk:"id"`
	DomainName         types.String `tfsdk:"domain_name"`
	LoadBalancerID     types.String `tfsdk:"advanced_load_balancer_id"`
	PoolID             types.String `tfsdk:"advanced_load_balancer_pool_id"`
	Protocol           types.String `tfsdk:"protocol"`
	AgreementRule      types.String `tfsdk:"agreement_rule"`
	IntervalMs         types.Int64  `tfsdk:"interval_ms"`
	Notify             types.Bool   `tfsdk:"notify"`
	NotificationEmails types.String `tfsdk:"notification_emails"`
	CheckZones         types.String `tfsdk:"check_zones"`
	Probe              types.String `tfsdk:"probe"`
}

func (r *advancedLoadBalancerHealthCheckResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer_health_check"
}

func (r *advancedLoadBalancerHealthCheckResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Active health check for an advanced load balancer pool.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Composite identifier in the form domain_name:advanced_load_balancer_id:advanced_load_balancer_pool_id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the advanced load balancer belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"advanced_load_balancer_pool_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer pool identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"protocol": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check protocol.",
			},
			"agreement_rule": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How voting check-zone results become origin health (any, all, quorum).",
			},
			"interval_ms": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Probe interval in milliseconds.",
			},
			"notify": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether health transitions send notifications.",
			},
			"notification_emails": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Notification email addresses as a JSON array.",
			},
			"check_zones": tfhelper.JSONAttribute("Check zones."),
			"probe":       tfhelper.JSONAttribute("Probe configuration."),
		},
	}
}

func (r *advancedLoadBalancerHealthCheckResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *advancedLoadBalancerHealthCheckResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data advancedLoadBalancerHealthCheckModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	write, err := expandAdvancedLoadBalancerHealthCheckWrite(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckStore(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.PoolID.ValueString(),
		).
		AdvancedLoadBalancerHealthCheckWrite(write).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to create advanced load balancer health check: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	healthCheck := result.GetData()
	flattenAdvancedLoadBalancerHealthCheck(&healthCheck, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerHealthCheckResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data advancedLoadBalancerHealthCheckModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckShow(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.PoolID.ValueString(),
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
			fmt.Sprintf("Unable to read advanced load balancer health check: %s", sdkErr),
		)
		return
	}

	healthCheck := result.GetData()
	flattenAdvancedLoadBalancerHealthCheck(&healthCheck, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerHealthCheckResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data advancedLoadBalancerHealthCheckModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	update, err := expandAdvancedLoadBalancerHealthCheckUpdate(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.PoolID.ValueString(),
		).
		AdvancedLoadBalancerHealthCheckUpdate(update).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to update advanced load balancer health check: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	healthCheck := result.GetData()
	flattenAdvancedLoadBalancerHealthCheck(&healthCheck, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *advancedLoadBalancerHealthCheckResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data advancedLoadBalancerHealthCheckModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckDestroy(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.PoolID.ValueString(),
		).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete advanced load balancer health check: %s", sdkErr),
		)
	}
}

func (r *advancedLoadBalancerHealthCheckResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:advanced_load_balancer_id:advanced_load_balancer_pool_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("advanced_load_balancer_id"), parts[1])...)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("advanced_load_balancer_pool_id"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func expandAdvancedLoadBalancerHealthCheckWrite(
	data advancedLoadBalancerHealthCheckModel,
) (cdn.AdvancedLoadBalancerHealthCheckWrite, error) {
	write := cdn.AdvancedLoadBalancerHealthCheckWrite{
		Protocol:      data.Protocol.ValueString(),
		AgreementRule: data.AgreementRule.ValueString(),
		IntervalMs:    tfhelper.Int32(data.IntervalMs),
		Notify:        data.Notify.ValueBool(),
	}

	if err := tfhelper.UnmarshalJSON(data.NotificationEmails, &write.NotificationEmails); err != nil {
		return write, err
	}

	if err := tfhelper.UnmarshalJSON(data.CheckZones, &write.CheckZones); err != nil {
		return write, err
	}

	if err := tfhelper.UnmarshalJSON(data.Probe, &write.Probe); err != nil {
		return write, err
	}

	return write, nil
}

func expandAdvancedLoadBalancerHealthCheckUpdate(
	data advancedLoadBalancerHealthCheckModel,
) (cdn.AdvancedLoadBalancerHealthCheckUpdate, error) {
	update := cdn.AdvancedLoadBalancerHealthCheckUpdate{
		Protocol:      data.Protocol.ValueString(),
		AgreementRule: data.AgreementRule.ValueString(),
		IntervalMs:    tfhelper.Int32(data.IntervalMs),
		Notify:        data.Notify.ValueBool(),
	}

	if err := tfhelper.UnmarshalJSON(data.NotificationEmails, &update.NotificationEmails); err != nil {
		return update, err
	}

	if err := tfhelper.UnmarshalJSON(data.CheckZones, &update.CheckZones); err != nil {
		return update, err
	}

	var probe cdn.AdvancedLoadBalancerHealthCheckFieldsProbe
	if err := tfhelper.UnmarshalJSON(data.Probe, &probe); err != nil {
		return update, err
	}

	if !data.Probe.IsNull() && !data.Probe.IsUnknown() && data.Probe.ValueString() != "" {
		update.Probe = &probe
	}

	return update, nil
}

func flattenAdvancedLoadBalancerHealthCheck(
	healthCheck *cdn.AdvancedLoadBalancerHealthCheck,
	data *advancedLoadBalancerHealthCheckModel,
) {
	data.ID = types.StringValue(strings.Join([]string{
		data.DomainName.ValueString(),
		data.LoadBalancerID.ValueString(),
		data.PoolID.ValueString(),
	}, ":"))

	if healthCheck == nil {
		return
	}

	data.Protocol = tfhelper.StringValue(healthCheck.Protocol)
	data.AgreementRule = tfhelper.StringValue(healthCheck.AgreementRule)
	data.IntervalMs = tfhelper.Int32Value(healthCheck.IntervalMs)
	data.Notify = tfhelper.BoolValue(healthCheck.Notify)
	data.CheckZones = tfhelper.JSONStringOrNull(healthCheck.CheckZones)
	data.Probe = tfhelper.JSONStringOrNull(healthCheck.Probe)
}
