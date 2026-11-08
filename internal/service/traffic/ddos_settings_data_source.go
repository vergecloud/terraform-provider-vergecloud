package traffic

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &ddosSettingsDataSource{}

// DdosSettingsDataSource reads domain-level DDoS protection settings.
func DdosSettingsDataSource() datasource.DataSource {
	return &ddosSettingsDataSource{}
}

type ddosSettingsDataSource struct {
	client *client.Client
}

func (d *ddosSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings"
}

func (d *ddosSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read domain-level DDoS protection settings.",
		Attributes: map[string]schema.Attribute{
			"domain_name":     schema.StringAttribute{Required: true},
			"id":              schema.StringAttribute{Computed: true},
			"is_enabled":      schema.BoolAttribute{Computed: true},
			"protection_mode": schema.StringAttribute{Computed: true},
			"captcha_service": schema.StringAttribute{Computed: true},
			"site_key":        schema.StringAttribute{Computed: true},
			"secret_key":      schema.StringAttribute{Computed: true},
			"ttl":             schema.Int64Attribute{Computed: true},
			"https_only":      schema.BoolAttribute{Computed: true},
			"preflight": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS preflight settings (JSON).",
			},
		},
	}
}

func (d *ddosSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *ddosSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ddosSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().DDoSAPI.
		DdosSettingsIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DDoS settings: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	settings := result.GetData()
	flattenDdosSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
