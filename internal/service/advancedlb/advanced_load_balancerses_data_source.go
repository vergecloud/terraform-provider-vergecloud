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

var _ datasource.DataSource = &advancedLoadBalancersesDataSource{}

// AdvancedLoadBalancersesDataSource reads Advanced load balancerses.
func AdvancedLoadBalancersesDataSource() datasource.DataSource {
	return &advancedLoadBalancersesDataSource{}
}

type advancedLoadBalancersesDataSource struct {
	client *client.Client
}

type advancedLoadBalancersesDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Items      types.String `tfsdk:"items"`
}

func (d *advancedLoadBalancersesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancerses"
}

func (d *advancedLoadBalancersesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read Advanced load balancerses for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to read Advanced load balancerses for.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw JSON payload returned by the API.",
			},
		},
	}
}

func (d *advancedLoadBalancersesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *advancedLoadBalancersesDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancersesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersShow(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read Advanced load balancerses: %s", client.SDKError(err, httpResp)))

		return
	}

	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
