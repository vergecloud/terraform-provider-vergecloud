package advancedlb

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &advancedLoadBalancerHealthStatusHistoryDataSource{}

// AdvancedLoadBalancerHealthStatusHistoryDataSource reads advanced load balancer health-status history.
func AdvancedLoadBalancerHealthStatusHistoryDataSource() datasource.DataSource {
	return &advancedLoadBalancerHealthStatusHistoryDataSource{}
}

type advancedLoadBalancerHealthStatusHistoryDataSource struct {
	client *client.Client
}

type advancedLoadBalancerHealthStatusHistoryModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	LoadBalancerID types.String `tfsdk:"advanced_load_balancer_id"`
	Cursor         types.String `tfsdk:"cursor"`
	PerPage        types.Int64  `tfsdk:"per_page"`
	SubjectType    types.String `tfsdk:"subject_type"`
	PoolID         types.String `tfsdk:"pool_id"`
	OriginID       types.String `tfsdk:"origin_id"`
	From           types.String `tfsdk:"from"`
	To             types.String `tfsdk:"to"`
	Items          types.String `tfsdk:"items"`
}

func (d *advancedLoadBalancerHealthStatusHistoryDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer_health_status_history"
}

func (d *advancedLoadBalancerHealthStatusHistoryDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read advanced load balancer health-status history.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Composite identifier in the form domain_name:advanced_load_balancer_id.",
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the advanced load balancer belongs to.",
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer identifier.",
			},
			"cursor": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Opaque base64 pagination cursor.",
			},
			"per_page": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Items per page.",
			},
			"subject_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Subject type filter.",
			},
			"pool_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Pool identifier filter.",
			},
			"origin_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Origin identifier filter.",
			},
			"from": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Start of the window (RFC3339).",
			},
			"to": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "End of the window (RFC3339).",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "History rows as a JSON array.",
			},
		},
	}
}

func (d *advancedLoadBalancerHealthStatusHistoryDataSource) Configure(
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

func (d *advancedLoadBalancerHealthStatusHistoryDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancerHealthStatusHistoryModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthStatusHistory(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
		)

	if value := tfhelper.StringPtr(data.Cursor); value != nil {
		request = request.Cursor(*value)
	}

	if value := tfhelper.Int32Ptr(data.PerPage); value != nil {
		request = request.PerPage(*value)
	}

	if value := tfhelper.StringPtr(data.SubjectType); value != nil {
		request = request.SubjectType(*value)
	}

	if value := tfhelper.StringPtr(data.PoolID); value != nil {
		request = request.PoolId(*value)
	}

	if value := tfhelper.StringPtr(data.OriginID); value != nil {
		request = request.OriginId(*value)
	}

	from, err := parseTimestamp(data.From)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Configuration",
			fmt.Sprintf("Invalid from timestamp: %s", err),
		)
		return
	}

	if from != nil {
		request = request.From(*from)
	}

	to, err := parseTimestamp(data.To)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Configuration",
			fmt.Sprintf("Invalid to timestamp: %s", err),
		)
		return
	}

	if to != nil {
		request = request.To(*to)
	}

	result, httpResp, err := request.Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to read advanced load balancer health status history: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	data.ID = types.StringValue(fmt.Sprintf(
		"%s:%s",
		data.DomainName.ValueString(),
		data.LoadBalancerID.ValueString(),
	))
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func parseTimestamp(value types.String) (*time.Time, error) {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil, nil //nolint:nilnil // absent timestamp is not an error
	}

	parsed, err := time.Parse(time.RFC3339, value.ValueString())
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
