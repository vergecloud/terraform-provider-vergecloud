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
	_ resource.Resource                = &loadBalancerPoolResource{}
	_ resource.ResourceWithImportState = &loadBalancerPoolResource{}
)

// LoadBalancerPoolResource manages a pool of a domain load balancer.
func LoadBalancerPoolResource() resource.Resource {
	return &loadBalancerPoolResource{}
}

type loadBalancerPoolResource struct {
	client *client.Client
}

type loadBalancerPoolModel struct {
	ID                   types.String `tfsdk:"id"`
	DomainName           types.String `tfsdk:"domain_name"`
	LoadBalancerID       types.String `tfsdk:"load_balancer_id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Status               types.Bool   `tfsdk:"status"`
	Priority             types.Int64  `tfsdk:"priority"`
	Method               types.String `tfsdk:"method"`
	GrpcStatus           types.Bool   `tfsdk:"grpc_status"`
	Keepalive            types.String `tfsdk:"keepalive"`
	NextUpstreamTcp      types.String `tfsdk:"next_upstream_tcp"`
	NextUpstreamTcpCodes types.String `tfsdk:"next_upstream_tcp_codes"`
	Regions              types.String `tfsdk:"regions"`
	HealthCheck          types.String `tfsdk:"health_check"`
	MonitoringStatus     types.String `tfsdk:"monitoring_status"`
}

func (r *loadBalancerPoolResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_pool"
}

func (r *loadBalancerPoolResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Pool of a VergeCloud domain load balancer.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pool identifier.",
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
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free-form description.",
			},
			"status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the pool is enabled.",
			},
			"priority": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Pool priority; zero means the default pool.",
			},
			"method": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancing method.",
			},
			"grpc_status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether gRPC proxying is enabled for the pool.",
			},
			"keepalive": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Keepalive setting.",
			},
			"next_upstream_tcp": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Next upstream TCP setting.",
			},
			"next_upstream_tcp_codes": tfhelper.JSONAttribute(
				"Status codes that trigger a switch to the next upstream.",
			),
			"regions": tfhelper.JSONAttribute(
				"Region identifiers as a JSON array.",
			),
			"health_check": tfhelper.JSONAttribute("Pool health check configuration."),
			"monitoring_status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pool monitoring status.",
			},
		},
	}
}

func (r *loadBalancerPoolResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *loadBalancerPoolResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data loadBalancerPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := cdn.LoadBalancerPoolStoreWithOrigin{
		Name:            data.Name.ValueString(),
		Status:          data.Status.ValueBool(),
		Method:          data.Method.ValueString(),
		Keepalive:       stringOrDefault(data.Keepalive, "off"),
		NextUpstreamTcp: stringOrDefault(data.NextUpstreamTcp, "off"),
	}
	body.Description = tfhelper.StringPtr(data.Description)
	body.Priority = tfhelper.Int32Ptr(data.Priority)
	body.GrpcStatus = tfhelper.BoolPtr(data.GrpcStatus)

	if !data.NextUpstreamTcpCodes.IsNull() && !data.NextUpstreamTcpCodes.IsUnknown() {
		var codes cdn.NextUpstreamTcpCodes
		if err := tfhelper.UnmarshalJSON(data.NextUpstreamTcpCodes, &codes); err != nil {
			resp.Diagnostics.AddError("Invalid Configuration", err.Error())
			return
		}

		body.NextUpstreamTcpCodes = &codes
	}

	if !data.Regions.IsNull() && !data.Regions.IsUnknown() {
		var regions []string
		if err := tfhelper.UnmarshalJSON(data.Regions, &regions); err != nil {
			resp.Diagnostics.AddError("Invalid Configuration", err.Error())
			return
		}

		body.Regions = regions
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsStore(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
		).
		LoadBalancerPoolStoreWithOrigin(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create load balancer pool: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenLoadBalancerPool(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerPoolResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data loadBalancerPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsShow(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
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
			fmt.Sprintf("Unable to read load balancer pool: %s", sdkErr),
		)
		return
	}

	current := result.GetData()
	flattenLoadBalancerPool(&current, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerPoolResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data loadBalancerPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := cdn.LoadBalancerPoolStoreWithoutOrigin{
		Id:              tfhelper.StringPtr(data.ID),
		Name:            tfhelper.StringPtr(data.Name),
		Description:     tfhelper.StringPtr(data.Description),
		Status:          tfhelper.BoolPtr(data.Status),
		Priority:        tfhelper.Int32Ptr(data.Priority),
		Method:          tfhelper.StringPtr(data.Method),
		GrpcStatus:      tfhelper.BoolPtr(data.GrpcStatus),
		Keepalive:       tfhelper.StringPtr(data.Keepalive),
		NextUpstreamTcp: tfhelper.StringPtr(data.NextUpstreamTcp),
	}

	if !data.NextUpstreamTcpCodes.IsNull() && !data.NextUpstreamTcpCodes.IsUnknown() {
		var codes cdn.NextUpstreamTcpCodes
		if err := tfhelper.UnmarshalJSON(data.NextUpstreamTcpCodes, &codes); err != nil {
			resp.Diagnostics.AddError("Invalid Configuration", err.Error())
			return
		}

		body.NextUpstreamTcpCodes = &codes
	}

	if !data.Regions.IsNull() && !data.Regions.IsUnknown() {
		var regions []string
		if err := tfhelper.UnmarshalJSON(data.Regions, &regions); err != nil {
			resp.Diagnostics.AddError("Invalid Configuration", err.Error())
			return
		}

		body.Regions = regions
	}

	result, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsUpdatePool(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.ID.ValueString(),
		).
		LoadBalancerPoolStoreWithoutOrigin(body).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update load balancer pool: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenLoadBalancerPool(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *loadBalancerPoolResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data loadBalancerPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsDestroy(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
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
			fmt.Sprintf("Unable to delete load balancer pool: %s", sdkErr),
		)
	}
}

func (r *loadBalancerPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:load_balancer_id:pool_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)
}

func flattenLoadBalancerPool(pool *cdn.LoadBalancerPool, data *loadBalancerPoolModel) {
	if pool == nil {
		return
	}

	data.ID = tfhelper.StringValue(pool.Id)
	data.Name = tfhelper.StringValue(pool.Name)
	data.Description = tfhelper.StringValue(pool.Description)
	data.Status = tfhelper.BoolValue(pool.Status)
	data.Priority = tfhelper.Int32Value(pool.Priority)
	data.Method = tfhelper.StringValue(pool.Method)
	data.GrpcStatus = tfhelper.BoolValue(pool.GrpcStatus)
	data.Keepalive = tfhelper.StringValue(pool.Keepalive)
	data.NextUpstreamTcp = tfhelper.StringValue(pool.NextUpstreamTcp)
	data.NextUpstreamTcpCodes = tfhelper.JSONStringOrNull(pool.NextUpstreamTcpCodes)
	data.Regions = tfhelper.JSONStringOrNull(regionIDs(pool.Regions))
	data.HealthCheck = tfhelper.JSONStringOrNull(pool.HealthCheck)
	data.MonitoringStatus = types.StringNull()

	if status := pool.MonitoringStatus.Get(); status != nil {
		data.MonitoringStatus = types.StringValue(string(*status))
	}
}

func regionIDs(regions []cdn.LoadBalancerRegion) []string {
	if regions == nil {
		return nil
	}

	ids := make([]string, 0, len(regions))
	for _, region := range regions {
		if region.Id != nil {
			ids = append(ids, *region.Id)
		}
	}

	return ids
}

func stringOrDefault(value types.String, fallback string) string {
	if value.IsNull() || value.IsUnknown() {
		return fallback
	}

	return value.ValueString()
}
