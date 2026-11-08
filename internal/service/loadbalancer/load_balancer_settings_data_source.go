package loadbalancer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &loadBalancerSettingsDataSource{}

// LoadBalancerSettingsDataSource reads domain-level load balancer settings.
func LoadBalancerSettingsDataSource() datasource.DataSource {
	return &loadBalancerSettingsDataSource{}
}

type loadBalancerSettingsDataSource struct {
	client *client.Client
}

func (d *loadBalancerSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer_settings"
}

func (d *loadBalancerSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read domain-level load balancer settings.",
		Attributes: map[string]schema.Attribute{
			"domain_name":       schema.StringAttribute{Required: true},
			"id":                schema.StringAttribute{Computed: true},
			"method":            schema.StringAttribute{Computed: true},
			"next_upstream_tcp": schema.StringAttribute{Computed: true},
			"next_upstream_tcp_codes": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Next upstream status codes (JSON).",
			},
			"protocol":     schema.StringAttribute{Computed: true},
			"grpc_status":  schema.BoolAttribute{Computed: true},
			"keepalive":    schema.StringAttribute{Computed: true},
			"max_fails":    schema.Float64Attribute{Computed: true},
			"fail_timeout": schema.StringAttribute{Computed: true},
		},
	}
}

func (d *loadBalancerSettingsDataSource) Configure(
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

func (d *loadBalancerSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data loadBalancerSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().LoadBalancingAPI.
		LoadBalancersSettingsShow(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to read load balancer settings: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	settings := result.GetData()
	flattenLoadBalancerSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
