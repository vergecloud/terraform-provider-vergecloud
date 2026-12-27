package rate_limit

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

var _ datasource.DataSource = &RateLimitingSettingsDataSource{}

func NewRateLimitingSettingsDataSource() datasource.DataSource {
	return &RateLimitingSettingsDataSource{}
}

type RateLimitingSettingsDataSource struct {
	client *client.Client
}

func (d *RateLimitingSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rate_limiting_settings"
}

func (d *RateLimitingSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a rate_limiting_settings data source.",
		Attributes: map[string]schema.Attribute{
			"ddos_detection": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"exclude_sources": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *RateLimitingSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for rate_limiting_settings: %s", err),
		)
		return
	}

	d.client = c
}

func (d *RateLimitingSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config RateLimitingSettingsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/rate-limit/%v/settings", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading rate_limiting_settings", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no rate_limiting_settings.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read rate_limiting_settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
