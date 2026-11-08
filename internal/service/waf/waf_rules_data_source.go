package waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &wafRulesDataSource{}

// WafRulesDataSource lists WAF rules for a domain.
func WafRulesDataSource() datasource.DataSource {
	return &wafRulesDataSource{}
}

type wafRulesDataSource struct {
	client *client.Client
}

type wafRulesModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	IDs        []types.String `tfsdk:"ids"`
	Items      types.String   `tfsdk:"items"`
}

func (d *wafRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_rules"
}

func (d *wafRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List WAF rules for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to list rules for.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "WAF rule IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Rules as a JSON array.",
			},
		},
	}
}

func (d *wafRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *wafRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data wafRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().WAFAPI.
		WafRulesIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list WAF rules: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	entries := result.GetData()
	ids := make([]types.String, 0, len(entries))
	rules := make([]cdn.WafRuleOutput, 0, len(entries))
	for _, entry := range entries {
		rule := entry.GetData()
		if rule.Id != nil {
			ids = append(ids, types.StringValue(*rule.Id))
		}

		rules = append(rules, rule)
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(rules)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
