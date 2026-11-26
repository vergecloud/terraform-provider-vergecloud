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

var _ datasource.DataSource = &FirewallTemplatesDataSource{}

func NewFirewallTemplatesDataSource() datasource.DataSource {
	return &FirewallTemplatesDataSource{}
}

type FirewallTemplatesDataSource struct {
	client *client.Client
}

func (d *FirewallTemplatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_templates"
}

func (d *FirewallTemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a firewall_templates data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"category": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"regular_expression": schema.StringAttribute{
				Computed:    true,
				Description: "Wireshark display filter / firewall filter expression",
			},
			"action": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"action_details": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"mode": schema.Int64Attribute{
						Computed: true,
					},
					"ttl": schema.Int64Attribute{
						Computed: true,
					},
					"https_only": schema.BoolAttribute{
						Computed: true,
					},
					"rlimit": schema.BoolAttribute{
						Computed: true,
					},
					"challenge": schema.BoolAttribute{
						Computed: true,
					},
					"waf": schema.BoolAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"meta": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"icon": schema.StringAttribute{
						Computed: true,
					},
					"color": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
		},
	}
}

func (d *FirewallTemplatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for firewall_templates: %s", err),
		)
		return
	}

	d.client = c
}

func (d *FirewallTemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config FirewallTemplatesModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/firewall-templates/%v", url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading firewall_templates", err.Error())
		return
	}

	var result client.FirewallTemplate
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no firewall_templates.")
		return
	}

	config.FromClientModel(&result)

	tflog.Trace(ctx, "read firewall_templates data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
