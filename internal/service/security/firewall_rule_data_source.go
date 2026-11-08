package security

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &firewallRuleDataSource{}

// FirewallRuleDataSource reads a single firewall rule.
func FirewallRuleDataSource() datasource.DataSource {
	return &firewallRuleDataSource{}
}

type firewallRuleDataSource struct {
	client *client.Client
}

func (d *firewallRuleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (d *firewallRuleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read a VergeCloud firewall rule.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the rule belongs to.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Firewall rule identifier.",
			},
			"name":        schema.StringAttribute{Computed: true},
			"filter_expr": schema.StringAttribute{Computed: true},
			"action":      schema.StringAttribute{Computed: true},
			"priority":    schema.Int64Attribute{Computed: true},
			"is_enabled":  schema.BoolAttribute{Computed: true},
			"note":        schema.StringAttribute{Computed: true},
			"action_details": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Action details object (JSON).",
			},
		},
	}
}

func (d *firewallRuleDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *firewallRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data firewallRuleModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().FirewallAPI.
		FirewallRulesShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	rule := result.GetData()
	flattenFirewallRule(&rule, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
