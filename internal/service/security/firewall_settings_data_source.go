package security

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &firewallSettingsDataSource{}

// FirewallSettingsDataSource reads domain-level firewall settings.
func FirewallSettingsDataSource() datasource.DataSource {
	return &firewallSettingsDataSource{}
}

type firewallSettingsDataSource struct {
	client *client.Client
}

func (d *firewallSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_settings"
}

func (d *firewallSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read domain-level firewall settings.",
		Attributes: map[string]schema.Attribute{
			"domain_name":           schema.StringAttribute{Required: true},
			"id":                    schema.StringAttribute{Computed: true},
			"is_enabled":            schema.BoolAttribute{Computed: true},
			"default_action":        schema.StringAttribute{Computed: true},
			"verify_sni":            schema.BoolAttribute{Computed: true},
			"skip_global_whitelist": schema.BoolAttribute{Computed: true},
			"skip_global_firewall":  schema.BoolAttribute{Computed: true},
			"default_action_details": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Default action details (JSON).",
			},
		},
	}
}

func (d *firewallSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *firewallSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data firewallSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().FirewallAPI.
		FirewallSettingsIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall settings: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	settings := result.GetData()
	flattenFirewallSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
