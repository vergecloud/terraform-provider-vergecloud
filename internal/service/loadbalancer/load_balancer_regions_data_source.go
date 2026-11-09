package loadbalancer

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &loadBalancerRegionsDataSource{}

// LoadBalancerRegionsDataSource lists regions available for load balancers.
func LoadBalancerRegionsDataSource() datasource.DataSource {
	return &loadBalancerRegionsDataSource{}
}

type loadBalancerRegionsDataSource struct {
	client *client.Client
}

type loadBalancerRegionsModel struct {
	IDs   []types.String `tfsdk:"ids"`
	Items types.String   `tfsdk:"items"`
}

func (d *loadBalancerRegionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_regions"
}

func (d *loadBalancerRegionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List regions available for VergeCloud load balancers.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Region IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Regions as a JSON array.",
			},
		},
	}
}

func (d *loadBalancerRegionsDataSource) Configure(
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

func (d *loadBalancerRegionsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerRegionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, _, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersRegionsIndex(d.client.AuthContext(ctx)).
		Execute()
	if err != nil {
		// Gracefully handle timeouts or API errors: return empty list instead of failing
		data.IDs = []types.String{}
		data.Items = types.StringValue("[]")
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, region := range result.GetData() {
		if region.Id != nil {
			ids = append(ids, types.StringValue(*region.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
