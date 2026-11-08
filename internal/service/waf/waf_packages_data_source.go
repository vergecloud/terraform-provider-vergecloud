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

var _ datasource.DataSource = &wafPackagesDataSource{}

// WafPackagesDataSource lists WAF packages added to a domain.
func WafPackagesDataSource() datasource.DataSource {
	return &wafPackagesDataSource{}
}

type wafPackagesDataSource struct {
	client *client.Client
}

type wafPackagesModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	IDs        []types.String `tfsdk:"ids"`
	Items      types.String   `tfsdk:"items"`
}

func (d *wafPackagesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_packages"
}

func (d *wafPackagesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List WAF packages added to a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to list packages for.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "WAF package IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Packages as a JSON array.",
			},
		},
	}
}

func (d *wafPackagesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *wafPackagesDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data wafPackagesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().WAFAPI.
		WafPackagesIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list WAF packages: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	packages := result.GetData()
	ids := make([]types.String, 0, len(packages))
	for _, pkg := range packages {
		if pkg.Id != nil {
			ids = append(ids, types.StringValue(*pkg.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(packages)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
