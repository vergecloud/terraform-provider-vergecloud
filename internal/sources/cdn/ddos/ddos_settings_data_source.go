package ddos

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

var _ datasource.DataSource = &DdosSettingsDataSource{}

func NewDdosSettingsDataSource() datasource.DataSource {
	return &DdosSettingsDataSource{}
}

type DdosSettingsDataSource struct {
	client *client.Client
}

func (d *DdosSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings"
}

func (d *DdosSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a ddos_settings data source.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"protection_mode": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"captcha_service": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"ttl": schema.Int64Attribute{
				Computed:    true,
				Description: "Time in seconds for cookie max-age",
			},
			"https_only": schema.BoolAttribute{
				Computed:    true,
				Description: "Adds \"SameSite=None; Secure\" to set-cookie header",
			},
			"preflight": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"access_origin":         schema.StringAttribute{Computed: true},
					"access_credentials":    schema.StringAttribute{Computed: true},
					"access_methods":        schema.ListAttribute{Computed: true, ElementType: types.StringType},
					"access_headers":        schema.StringAttribute{Computed: true},
					"access_expose_headers": schema.StringAttribute{Computed: true},
				},

				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *DdosSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for ddos_settings: %s", err),
		)
		return
	}

	d.client = c
}

func (d *DdosSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config DdosSettingsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ddos_settings", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no ddos_settings.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read ddos_settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
