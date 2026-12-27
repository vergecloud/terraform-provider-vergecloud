package waf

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

var _ datasource.DataSource = &WafSettingsDataSource{}

func NewWafSettingsDataSource() datasource.DataSource {
	return &WafSettingsDataSource{}
}

type WafSettingsDataSource struct {
	client *client.Client
}

func (d *WafSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_waf_settings"
}

func (d *WafSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a waf_settings data source.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"mode": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"log_redaction": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"cookies":            schema.ListAttribute{Computed: true, ElementType: types.StringType},
					"headers":            schema.ListAttribute{Computed: true, ElementType: types.StringType},
					"all_headers":        schema.BoolAttribute{Computed: true},
					"body":               schema.BoolAttribute{Computed: true},
					"records":            schema.BoolAttribute{Computed: true},
					"replacement_string": schema.StringAttribute{Computed: true},
				},

				Description: "",
			},
			"packages": schema.StringAttribute{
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

func (d *WafSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for waf_settings: %s", err),
		)
		return
	}

	d.client = c
}

func (d *WafSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config WafSettingsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/waf/%v/settings", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading waf_settings", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no waf_settings.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read waf_settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
