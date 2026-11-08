package advancedlb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &advancedLoadBalancerDataSource{}

// AdvancedLoadBalancerDataSource reads a single advanced load balancer.
func AdvancedLoadBalancerDataSource() datasource.DataSource {
	return &advancedLoadBalancerDataSource{}
}

type advancedLoadBalancerDataSource struct {
	client *client.Client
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
		MarkdownDescription: "Read a VergeCloud advanced load balancer.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Advanced load balancer identifier.",
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the advanced load balancer belongs to.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Advanced load balancer name.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Free-form description.",
			},
			"steering_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pool steering mode.",
			},
			"answer_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DNS answer mode.",
			},
			"record_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DNS record family.",
			},
			"fallback_pool_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier of the designated fallback pool.",
			},
			"records": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Managed DNS records (JSON).",
			},
			"pools": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Pools with their origins (JSON).",
			},
		},
	}
}

func (d *advancedLoadBalancerDataSource) Configure(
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

func (d *advancedLoadBalancerDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data advancedLoadBalancerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to read advanced load balancer: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	detail := result.GetData()
	flattenAdvancedLoadBalancer(&detail, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
