package firewall

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &FirewallSettingsDataSource{}

func NewFirewallSettingsDataSource() datasource.DataSource {
	return &FirewallSettingsDataSource{}
}

type FirewallSettingsDataSource struct {
	client *client.Client
}

func (d *FirewallSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_settings"
}

func (d *FirewallSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a firewall_settings data source.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"default_action": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"verify_sni": schema.BoolAttribute{
				Computed:    true,
				Description: "True to verify that SNI and hostname are equal",
			},
			"skip_global_whitelist": schema.BoolAttribute{
				Computed:    true,
				Description: "Shows whether global whitelist should be skipped for the domain or not",
			},
			"skip_global_firewall": schema.BoolAttribute{
				Computed:    true,
				Description: "Shows whether global firewall should be skipped for the domain or not",
			},
			"default_action_details": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *FirewallSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for firewall_settings: %s", err),
		)
		return
	}

	d.client = c
}

func (d *FirewallSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config FirewallSettingsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/firewall/%v/settings", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading firewall_settings", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no firewall_settings.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read firewall_settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
