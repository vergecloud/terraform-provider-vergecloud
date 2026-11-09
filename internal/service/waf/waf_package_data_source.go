package waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &wafPackageDataSource{}

// WafPackageDataSource reads a single WAF package added to a domain.
func WafPackageDataSource() datasource.DataSource {
	return &wafPackageDataSource{}
}

type wafPackageDataSource struct {
	client *client.Client
}

func (d *wafPackageDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_package"
}

func (d *wafPackageDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read a WAF package added to a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the package belongs to.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "WAF package identifier.",
			},
			"name": schema.StringAttribute{Computed: true},
			"waf_provider": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Package provider object (JSON).",
			},
			"params": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Package parameters object (JSON).",
			},
			"disabled_rules": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Rule IDs disabled on this domain package.",
			},
			"disabled_rulesets": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Ruleset IDs disabled on this domain package.",
			},
		},
	}
}

func (d *wafPackageDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *wafPackageDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data wafPackageModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().WAFAPI.
		WafPackagesShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF package: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	pkg := result.GetData()
	flattenWafPackageDetails(&pkg, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
