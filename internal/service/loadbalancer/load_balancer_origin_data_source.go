package loadbalancer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &loadBalancerOriginDataSource{}

// LoadBalancerOriginDataSource reads a single origin of a domain load balancer pool.
func LoadBalancerOriginDataSource() datasource.DataSource {
	return &loadBalancerOriginDataSource{}
}

type loadBalancerOriginDataSource struct {
	client *client.Client
}

func (d *loadBalancerOriginDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_origin"
}

func (d *loadBalancerOriginDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read an origin of a VergeCloud domain load balancer pool.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the load balancer belongs to.",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer identifier.",
			},
			"load_balancer_pool_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Pool identifier.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Origin identifier.",
			},
			"name":                schema.StringAttribute{Computed: true},
			"health_check_status": schema.StringAttribute{Computed: true},
			"status":              schema.BoolAttribute{Computed: true},
			"address":             schema.StringAttribute{Computed: true},
			"port":                schema.Int64Attribute{Computed: true},
			"weight":              schema.Int64Attribute{Computed: true},
			"protocol":            schema.StringAttribute{Computed: true},
			"host_header":         schema.StringAttribute{Computed: true},
		},
	}
}

func (d *loadBalancerOriginDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *loadBalancerOriginDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerOriginModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer origin: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	origin := result.GetData()
	flattenLoadBalancerOrigin(&origin, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
