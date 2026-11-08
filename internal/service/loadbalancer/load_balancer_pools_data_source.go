package loadbalancer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &loadBalancerPoolsDataSource{}

// LoadBalancerPoolsDataSource lists pools of a domain load balancer.
func LoadBalancerPoolsDataSource() datasource.DataSource {
	return &loadBalancerPoolsDataSource{}
}

type loadBalancerPoolsDataSource struct {
	client *client.Client
}

type loadBalancerPoolsModel struct {
	DomainName     types.String   `tfsdk:"domain_name"`
	LoadBalancerID types.String   `tfsdk:"load_balancer_id"`
	IDs            []types.String `tfsdk:"ids"`
	Items          types.String   `tfsdk:"items"`
}

func (d *loadBalancerPoolsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_pools"
}

func (d *loadBalancerPoolsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List pools of a VergeCloud domain load balancer.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the load balancer belongs to.",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancer identifier.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Pool IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pools as a JSON array.",
			},
		},
	}
}

func (d *loadBalancerPoolsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *loadBalancerPoolsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerPoolsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsIndex(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list load balancer pools: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, pool := range result.GetData() {
		if pool.Id != nil {
			ids = append(ids, types.StringValue(*pool.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
