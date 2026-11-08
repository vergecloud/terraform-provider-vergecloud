package loadbalancer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = &loadBalancerSettingsResource{}
	_ resource.ResourceWithImportState = &loadBalancerSettingsResource{}
)

// LoadBalancerSettingsResource manages domain-level load balancer settings.
func LoadBalancerSettingsResource() resource.Resource {
	return &loadBalancerSettingsResource{}
}

type loadBalancerSettingsResource struct {
	client *client.Client
}

type loadBalancerSettingsModel struct {
	ID                   types.String  `tfsdk:"id"`
	DomainName           types.String  `tfsdk:"domain_name"`
	Method               types.String  `tfsdk:"method"`
	NextUpstreamTcp      types.String  `tfsdk:"next_upstream_tcp"`
	NextUpstreamTcpCodes types.String  `tfsdk:"next_upstream_tcp_codes"`
	Protocol             types.String  `tfsdk:"protocol"`
	GrpcStatus           types.Bool    `tfsdk:"grpc_status"`
	Keepalive            types.String  `tfsdk:"keepalive"`
	MaxFails             types.Float64 `tfsdk:"max_fails"`
	FailTimeout          types.String  `tfsdk:"fail_timeout"`
}

func (r *loadBalancerSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_settings"
}

func (r *loadBalancerSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain-level load balancer settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"method": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"next_upstream_tcp": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"next_upstream_tcp_codes": tfhelper.JSONAttribute(
				"Status codes that trigger a switch to the next upstream.",
			),
			"protocol": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"grpc_status": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"keepalive": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"max_fails": schema.Float64Attribute{
				Optional: true,
				Computed: true,
			},
			"fail_timeout": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
		},
	}
}

func (r *loadBalancerSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *loadBalancerSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data loadBalancerSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data loadBalancerSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data loadBalancerSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersSettingsShow(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer settings: %s", sdkErr),
		)
		return
	}

	settings := result.GetData()
	flattenLoadBalancerSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Settings cannot be deleted; removing them from state leaves the API values untouched.
}

func (r *loadBalancerSettingsResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *loadBalancerSettingsResource) apply(
	ctx context.Context,
	data *loadBalancerSettingsModel,
	diagnostics *diag.Diagnostics,
) bool {
	settings := cdn.LoadBalancerSetting{
		Method:          tfhelper.StringPtr(data.Method),
		NextUpstreamTcp: tfhelper.StringPtr(data.NextUpstreamTcp),
		Protocol:        tfhelper.StringPtr(data.Protocol),
		GrpcStatus:      tfhelper.BoolPtr(data.GrpcStatus),
		Keepalive:       tfhelper.StringPtr(data.Keepalive),
		FailTimeout:     tfhelper.StringPtr(data.FailTimeout),
	}

	if !data.MaxFails.IsNull() && !data.MaxFails.IsUnknown() {
		value := float32(data.MaxFails.ValueFloat64())
		settings.MaxFails = &value
	}

	if !data.NextUpstreamTcpCodes.IsNull() && !data.NextUpstreamTcpCodes.IsUnknown() {
		var codes cdn.NextUpstreamTcpCodes
		if err := tfhelper.UnmarshalJSON(data.NextUpstreamTcpCodes, &codes); err != nil {
			diagnostics.AddError("Invalid Configuration", err.Error())
			return false
		}

		settings.NextUpstreamTcpCodes = &codes
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersSettingsUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		LoadBalancerSetting(settings).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to update load balancer settings: %s",
				client.SDKError(err, httpResp),
			),
		)
		return false
	}

	updated := result.GetData()
	flattenLoadBalancerSettings(&updated, data)

	return true
}

func flattenLoadBalancerSettings(
	settings *cdn.LoadBalancerSetting,
	data *loadBalancerSettingsModel,
) {
	data.ID = data.DomainName

	if settings == nil {
		return
	}

	data.Method = tfhelper.StringValue(settings.Method)
	data.NextUpstreamTcp = tfhelper.StringValue(settings.NextUpstreamTcp)
	data.NextUpstreamTcpCodes = tfhelper.JSONStringOrNull(settings.NextUpstreamTcpCodes)
	data.Protocol = tfhelper.StringValue(settings.Protocol)
	data.GrpcStatus = tfhelper.BoolValue(settings.GrpcStatus)
	data.Keepalive = tfhelper.StringValue(settings.Keepalive)
	data.FailTimeout = tfhelper.StringValue(settings.FailTimeout)
	data.MaxFails = types.Float64Null()

	if settings.MaxFails != nil {
		data.MaxFails = types.Float64Value(float64(*settings.MaxFails))
	}
}
