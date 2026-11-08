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

var _ datasource.DataSource = &loadBalancerOriginsDataSource{}

// LoadBalancerOriginsDataSource lists origins of a domain load balancer pool.
func LoadBalancerOriginsDataSource() datasource.DataSource {
	return &loadBalancerOriginsDataSource{}
}

type loadBalancerOriginsDataSource struct {
	client *client.Client
}

type loadBalancerOriginsModel struct {
	DomainName         types.String   `tfsdk:"domain_name"`
	LoadBalancerID     types.String   `tfsdk:"load_balancer_id"`
	LoadBalancerPoolID types.String   `tfsdk:"load_balancer_pool_id"`
	IDs                []types.String `tfsdk:"ids"`
	Items              types.String   `tfsdk:"items"`
}

func (d *loadBalancerOriginsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_origins"
}

func (d *loadBalancerOriginsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List origins of a VergeCloud domain load balancer pool.",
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
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Origin IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Origins as a JSON array.",
			},
		},
	}
}

func (d *loadBalancerOriginsDataSource) Configure(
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

func (d *loadBalancerOriginsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerOriginsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersPoolsOriginsIndex(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.LoadBalancerID.ValueString(),
			data.LoadBalancerPoolID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list load balancer origins: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, origin := range result.GetData() {
		if origin.Id != nil {
			ids = append(ids, types.StringValue(*origin.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
