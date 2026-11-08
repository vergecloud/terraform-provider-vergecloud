package security

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &firewallRulesDataSource{}

// FirewallRulesDataSource lists firewall rules for a domain.
func FirewallRulesDataSource() datasource.DataSource {
	return &firewallRulesDataSource{}
}

type firewallRulesDataSource struct {
	client *client.Client
}

type firewallRulesModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	IDs        []types.String `tfsdk:"ids"`
	Items      types.String   `tfsdk:"items"`
}

func (d *firewallRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rules"
}

func (d *firewallRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List firewall rules for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to list rules for.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Firewall rule IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Rules as a JSON array.",
			},
		},
	}
}

func (d *firewallRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *firewallRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data firewallRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().FirewallAPI.
		FirewallRulesIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list firewall rules: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, rule := range result.GetData() {
		if rule.Id != nil {
			ids = append(ids, types.StringValue(*rule.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
