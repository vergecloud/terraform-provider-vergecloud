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

var _ datasource.DataSource = &advancedLoadBalancerDataSource{}

// AdvancedLoadBalancerDataSource reads Advanced load balancer.
func AdvancedLoadBalancerDataSource() datasource.DataSource {
	return &advancedLoadBalancerDataSource{}
}

type advancedLoadBalancerDataSource struct {
	client *client.Client
}

type advancedLoadBalancerDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Items      types.String `tfsdk:"items"`
}

func (d *advancedLoadBalancerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancer"
}

func (d *advancedLoadBalancerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read Advanced load balancer for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to read Advanced load balancer for.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw JSON payload returned by the API.",
			},
		},
	}
}

func (d *advancedLoadBalancerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *advancedLoadBalancerDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancerDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersShow(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read Advanced load balancer: %s", client.SDKError(err, httpResp)))

		return
	}

	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
