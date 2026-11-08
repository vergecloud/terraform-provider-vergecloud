package waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &wafSettingsDataSource{}

// WafSettingsDataSource reads domain-level WAF settings.
func WafSettingsDataSource() datasource.DataSource {
	return &wafSettingsDataSource{}
}

type wafSettingsDataSource struct {
	client *client.Client
}

func (d *wafSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_settings"
}

func (d *wafSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read domain-level WAF settings.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to read settings for.",
			},
			"id":         schema.StringAttribute{Computed: true},
			"is_enabled": schema.BoolAttribute{Computed: true},
			"mode":       schema.StringAttribute{Computed: true},
			"log_redaction": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Log redaction settings (JSON).",
			},
			"packages": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain WAF packages (JSON array).",
			},
		},
	}
}

func (d *wafSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *wafSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data wafSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().WAFAPI.
		WafSettingsIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF settings: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	settings := result.GetData()
	flattenWafSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
