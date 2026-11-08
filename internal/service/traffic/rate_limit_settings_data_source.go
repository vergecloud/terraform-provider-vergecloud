package traffic

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &rateLimitSettingsDataSource{}

// RateLimitSettingsDataSource reads domain-level rate limiting settings.
func RateLimitSettingsDataSource() datasource.DataSource {
	return &rateLimitSettingsDataSource{}
}

type rateLimitSettingsDataSource struct {
	client *client.Client
}

func (d *rateLimitSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_settings"
}

func (d *rateLimitSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read domain-level rate limiting settings.",
		Attributes: map[string]schema.Attribute{
			"domain_name":     schema.StringAttribute{Required: true},
			"id":              schema.StringAttribute{Computed: true},
			"ddos_detection":  schema.BoolAttribute{Computed: true},
			"exclude_sources": schema.ListAttribute{ElementType: types.StringType, Computed: true},
		},
	}
}

func (d *rateLimitSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *rateLimitSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data rateLimitSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().RateLimitingAPI.
		RateLimitingSettingsIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to read rate limiting settings: %s",
				client.SDKError(err, httpResp),
			),
		)
		return
	}

	settings := result.GetData()
	flattenRateLimitSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
