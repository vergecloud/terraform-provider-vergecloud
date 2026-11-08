package traffic

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &healthCheckResource{}
	_ resource.ResourceWithImportState = &healthCheckResource{}
)

// HealthCheckResource manages a domain active health check.
func HealthCheckResource() resource.Resource {
	return &healthCheckResource{}
}

type healthCheckResource struct {
	client *client.Client
}

type healthCheckModel struct {
	ID            types.String `tfsdk:"id"`
	DomainName    types.String `tfsdk:"domain_name"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	Origin        types.String `tfsdk:"origin"`
	OriginType    types.String `tfsdk:"origin_type"`
	Upstreams     types.List   `tfsdk:"upstreams"`
	Interval      types.Int64  `tfsdk:"interval"`
	Threshold     types.Int64  `tfsdk:"threshold"`
	Type          types.String `tfsdk:"type"`
	Status        types.Bool   `tfsdk:"status"`
	Retries       types.Int64  `tfsdk:"retries"`
	Zones         types.String `tfsdk:"zones"`
	RequestConfig types.String `tfsdk:"request_config"`
}

func (r *healthCheckResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check"
}

func (r *healthCheckResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Active health check for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Health check identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the health check belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Free-form description.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"origin": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Origin IP/host or record ID.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"origin_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Origin type.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"upstreams": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Upstreams monitored by the health check.",
			},
			"interval": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Check interval in milliseconds.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"threshold": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Failure threshold.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check type.",
			},
			"status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the health check is enabled.",
			},
			"retries": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Number of immediate retries in case of a timeout.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"zones": tfhelper.JSONAttribute(
				"Health check zones array, see the VergeCloud API reference.",
			),
			"request_config": tfhelper.JSONAttribute(
				"Health check request configuration object, see the VergeCloud API reference.",
			),
		},
	}
}

func (r *healthCheckResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *healthCheckResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data healthCheckModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	check, err := expandHealthCheck(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		HealthCheck(check).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create health check: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenHealthCheck(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *healthCheckResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data healthCheckModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckShow(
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
			fmt.Sprintf("Unable to read health check: %s", sdkErr),
		)
		return
	}

	check := result.GetData()
	flattenHealthCheck(&check, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *healthCheckResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data healthCheckModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	check, err := expandHealthCheck(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		HealthCheck(check).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update health check: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenHealthCheck(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *healthCheckResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data healthCheckModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckDestroy(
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
			fmt.Sprintf("Unable to delete health check: %s", sdkErr),
		)
	}
}

func (r *healthCheckResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:health_check_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func expandHealthCheck(data healthCheckModel) (cdn.HealthCheck, error) {
	check := cdn.HealthCheck{
		Name:        tfhelper.StringPtr(data.Name),
		Description: tfhelper.StringPtr(data.Description),
		Origin:      tfhelper.StringPtr(data.Origin),
		OriginType:  tfhelper.StringPtr(data.OriginType),
		Upstreams:   expandStringList(data.Upstreams),
		Interval:    tfhelper.Int32Ptr(data.Interval),
		Threshold:   tfhelper.Int32Ptr(data.Threshold),
		Type:        tfhelper.StringPtr(data.Type),
		Status:      tfhelper.BoolPtr(data.Status),
		Retries:     tfhelper.Int32Ptr(data.Retries),
	}

	if !data.Zones.IsNull() && !data.Zones.IsUnknown() {
		var zones []cdn.HealthCheckZone
		if err := tfhelper.UnmarshalJSON(data.Zones, &zones); err != nil {
			return check, err
		}

		check.Zones = zones
	}

	if err := expandHealthCheckRequestConfig(data.RequestConfig, &check); err != nil {
		return check, err
	}

	return check, nil
}

func expandHealthCheckRequestConfig(value types.String, check *cdn.HealthCheck) error {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}

	var fields map[string]any
	if err := tfhelper.UnmarshalJSON(value, &fields); err != nil {
		return err
	}

	config := cdn.HealthCheckRequestConfig{}

	if _, ok := fields["method"]; ok {
		var httpConfig cdn.HttpConfig
		if err := tfhelper.UnmarshalJSON(value, &httpConfig); err != nil {
			return err
		}

		config.HttpConfig = &httpConfig
	} else {
		var tcpConfig cdn.TcpConfig
		if err := tfhelper.UnmarshalJSON(value, &tcpConfig); err != nil {
			return err
		}

		config.TcpConfig = &tcpConfig
	}

	check.RequestConfig = &config

	return nil
}

func flattenHealthCheck(check *cdn.HealthCheckView, data *healthCheckModel) {
	if check == nil {
		return
	}

	data.ID = tfhelper.StringValue(check.Id)
	data.Name = tfhelper.StringValue(check.Name)
	data.Description = tfhelper.StringValue(check.Description)
	data.Origin = tfhelper.StringValue(check.Origin)
	data.OriginType = tfhelper.StringValue(check.OriginType)
	data.Upstreams = flattenStringList(check.Upstreams)
	data.Interval = tfhelper.Int32Value(check.Interval)
	data.Threshold = tfhelper.Int32Value(check.Threshold)
	data.Type = tfhelper.StringValue(check.Type)
	data.Status = tfhelper.BoolValue(check.Status)
	data.Retries = tfhelper.Int32Value(check.Retries)
	data.Zones = tfhelper.JSONStringOrNull(check.Zones)
	data.RequestConfig = tfhelper.JSONStringOrNull(check.RequestConfig)
}
