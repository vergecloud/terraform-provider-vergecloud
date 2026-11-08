package loadbalancer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &loadBalancerPoolDataSource{}

// LoadBalancerPoolDataSource reads a single pool of a domain load balancer.
func LoadBalancerPoolDataSource() datasource.DataSource {
	return &loadBalancerPoolDataSource{}
}

type loadBalancerPoolDataSource struct {
	client *client.Client
}

func (d *loadBalancerPoolDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_pool"
}

func (d *loadBalancerPoolDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read a pool of a VergeCloud domain load balancer.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the load balancer belongs to.",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer identifier.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool identifier.",
			},
			"name":              schema.StringAttribute{Computed: true},
			"description":       schema.StringAttribute{Computed: true},
			"status":            schema.BoolAttribute{Computed: true},
			"priority":          schema.Int64Attribute{Computed: true},
			"method":            schema.StringAttribute{Computed: true},
			"grpc_status":       schema.BoolAttribute{Computed: true},
			"keepalive":         schema.StringAttribute{Computed: true},
			"next_upstream_tcp": schema.StringAttribute{Computed: true},
			"next_upstream_tcp_codes": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Next upstream status codes (JSON).",
			},
			"regions": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Region identifiers (JSON array).",
			},
			"health_check": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Health check configuration (JSON).",
			},
			"monitoring_status": schema.StringAttribute{Computed: true},
		},
	}
}

func (d *loadBalancerPoolDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *loadBalancerPoolDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerPoolModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer pool: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	pool := result.GetData()
	flattenLoadBalancerPool(&pool, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
