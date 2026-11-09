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

var _ datasource.DataSource = &advancedLoadBalancersHealthCheckDataSource{}

// AdvancedLoadBalancersHealthCheckDataSource reads Advanced load balancers health check.
func AdvancedLoadBalancersHealthCheckDataSource() datasource.DataSource {
	return &advancedLoadBalancersHealthCheckDataSource{}
}

type advancedLoadBalancersHealthCheckDataSource struct {
	client *client.Client
}

type advancedLoadBalancersHealthCheckDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Items      types.String `tfsdk:"items"`
}

func (d *advancedLoadBalancersHealthCheckDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancers_health_check"
}

func (d *advancedLoadBalancersHealthCheckDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read Advanced load balancers health check for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to read Advanced load balancers health check for.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw JSON payload returned by the API.",
			},
		},
	}
}

func (d *advancedLoadBalancersHealthCheckDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *advancedLoadBalancersHealthCheckDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancersHealthCheckDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersHealthCheckShow(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read Advanced load balancers health check: %s", client.SDKError(err, httpResp)))

		return
	}

	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
