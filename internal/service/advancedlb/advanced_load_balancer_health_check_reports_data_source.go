package advancedlb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &advancedLoadBalancerHealthCheckReportsDataSource{}

// AdvancedLoadBalancerHealthCheckReportsDataSource reads pool health-check reports.
func AdvancedLoadBalancerHealthCheckReportsDataSource() datasource.DataSource {
	return &advancedLoadBalancerHealthCheckReportsDataSource{}
}

type advancedLoadBalancerHealthCheckReportsDataSource struct {
	client *client.Client
}

type advancedLoadBalancerHealthCheckReportsModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	LoadBalancerID types.String `tfsdk:"advanced_load_balancer_id"`
	PoolID         types.String `tfsdk:"advanced_load_balancer_pool_id"`
	OriginID       types.String `tfsdk:"origin_id"`
	Type           types.String `tfsdk:"type"`
	Direction      types.String `tfsdk:"direction"`
	Period         types.Int64  `tfsdk:"period"`
	Page           types.Int64  `tfsdk:"page"`
	PerPage        types.Int64  `tfsdk:"per_page"`
	Items          types.String `tfsdk:"items"`
}

func (d *advancedLoadBalancerHealthCheckReportsDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer_health_check_reports"
}

func (d *advancedLoadBalancerHealthCheckReportsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read current-key health-check reports for an advanced load balancer pool origin.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Composite identifier in the form domain_name:advanced_load_balancer_id:advanced_load_balancer_pool_id:origin_id.",
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the advanced load balancer belongs to.",
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer identifier.",
			},
			"advanced_load_balancer_pool_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer pool identifier.",
			},
			"origin_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Origin identifier owned by the pool.",
			},
			"type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Report type filter.",
			},
			"direction": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Report direction filter.",
			},
			"period": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Report period filter.",
			},
			"page": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Page number.",
			},
			"per_page": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Items per page.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Reports as a JSON array.",
			},
		},
	}
}

func (d *advancedLoadBalancerHealthCheckReportsDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *advancedLoadBalancerHealthCheckReportsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancerHealthCheckReportsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckReports(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.PoolID.ValueString(),
		).
		OriginId(data.OriginID.ValueString())

	if value := tfhelper.StringPtr(data.Type); value != nil {
		request = request.Type_(*value)
	}

	if value := tfhelper.StringPtr(data.Direction); value != nil {
		request = request.Direction(*value)
	}

	if value := tfhelper.Int32Ptr(data.Period); value != nil {
		request = request.Period(*value)
	}

	if value := tfhelper.Int32Ptr(data.Page); value != nil {
		request = request.Page(*value)
	}

	if value := tfhelper.Int32Ptr(data.PerPage); value != nil {
		request = request.PerPage(*value)
	}

	result, httpResp, err := request.Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to read advanced load balancer health check reports: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	data.ID = types.StringValue(fmt.Sprintf(
		"%s:%s:%s:%s",
		data.DomainName.ValueString(),
		data.LoadBalancerID.ValueString(),
		data.PoolID.ValueString(),
		data.OriginID.ValueString(),
	))
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
