package account_firewall_rules

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &AccountFirewallRulesDataSource{}

func NewAccountFirewallRulesDataSource() datasource.DataSource {
	return &AccountFirewallRulesDataSource{}
}

type AccountFirewallRulesDataSource struct {
	client *client.Client
}

func (d *AccountFirewallRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_account_firewall_rules"
}

func (d *AccountFirewallRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a account_firewall_rules data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"filter_expr": schema.StringAttribute{
				Computed:    true,
				Description: "Wireshark-like filter expression",
			},
			"action": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"priority": schema.Int64Attribute{
				Computed:    true,
				Description: "Priority of the firewall rule",
			},
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"note": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"action_details": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"domain_selection_type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain_ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "Required unless `domain_selection_type` is `all`. When `include`, only these domains are targeted; when `exclude`, these domains are skipped. ",
			},
		},
	}
}

func (d *AccountFirewallRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for account_firewall_rules: %s", err),
		)
		return
	}

	d.client = c
}

func (d *AccountFirewallRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AccountFirewallRulesModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/account/firewall-rules/%v", url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading account_firewall_rules", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no account_firewall_rules.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read account_firewall_rules data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
