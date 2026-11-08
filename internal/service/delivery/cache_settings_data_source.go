// Package delivery implements VergeCloud delivery Terraform types.
package delivery

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

type cacheSettingsDataSource struct {
	client *client.Client
}

// CacheSettingsDataSourceModel describes the data source data model.
type CacheSettingsDataSourceModel struct {
	DomainName            types.String `tfsdk:"domain_name"`
	CacheDeveloperMode    types.Bool   `tfsdk:"cache_developer_mode"`
	CacheConsistentUptime types.Bool   `tfsdk:"cache_consistent_uptime"`
	CacheMaxSize          types.Int64  `tfsdk:"cache_max_size"`
	CacheStatus           types.String `tfsdk:"cache_status"`
	CacheMaxAge           types.String `tfsdk:"cache_max_age"`
	CachePageAny          types.String `tfsdk:"cache_page_any"`
	CacheBrowser          types.String `tfsdk:"cache_browser"`
	CacheBypassOnCookie   types.Bool   `tfsdk:"cache_bypass_on_cookie"`
	CacheCookie           types.String `tfsdk:"cache_cookie"`
	CacheArgs             types.Bool   `tfsdk:"cache_args"`
	CacheArg              types.String `tfsdk:"cache_arg"`
}

func CacheSettingsDataSource() datasource.DataSource {
	return &cacheSettingsDataSource{}
}

// Metadata sets the data source type name.
func (d *cacheSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_cache_settings"
}

// Schema defines the schema for the cache settings data source.
func (d *cacheSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch cache settings for a domain (CDN caching API).",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch cache settings for.",
				Required:            true,
			},
			"cache_developer_mode": schema.BoolAttribute{
				MarkdownDescription: "When true, disables edge caching so changes are visible immediately.",
				Computed:            true,
			},
			"cache_consistent_uptime": schema.BoolAttribute{
				MarkdownDescription: "Serve stale content when the origin is unreachable.",
				Computed:            true,
			},
			"cache_max_size": schema.Int64Attribute{
				MarkdownDescription: "Maximum size of cacheable content in bytes.",
				Computed:            true,
			},
			"cache_status": schema.StringAttribute{
				MarkdownDescription: "Cache key granularity: `off`, `uri`, or `query_string`.",
				Computed:            true,
			},
			"cache_max_age": schema.StringAttribute{
				MarkdownDescription: "Edge cache TTL (duration token such as `0s`, `1h`).",
				Computed:            true,
			},
			"cache_page_any": schema.StringAttribute{
				MarkdownDescription: "Edge cache TTL for non-2xx cacheable responses.",
				Computed:            true,
			},
			"cache_browser": schema.StringAttribute{
				MarkdownDescription: "Browser cache TTL (`default` or a duration token such as `1h`).",
				Computed:            true,
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				MarkdownDescription: "Bypass cache when matching cookies are present.",
				Computed:            true,
			},
			"cache_cookie": schema.StringAttribute{
				MarkdownDescription: "Cookie names considered for the cache key (comma-separated).",
				Computed:            true,
			},
			"cache_args": schema.BoolAttribute{
				MarkdownDescription: "Whether query string arguments are considered for caching.",
				Computed:            true,
			},
			"cache_arg": schema.StringAttribute{
				MarkdownDescription: "Query parameter names when `cache_args` is true (`&`-separated, e.g. `filter&sort`).",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *cacheSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches cache settings data.
func (d *cacheSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data CacheSettingsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	path := d.client.BuildPath(
		"/cdn/v1/caching/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	var settings models.CacheSettings

	err := d.client.Get(ctx, path, &settings)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read cache settings, got error: %s", err),
		)
		return
	}

	data.CacheDeveloperMode = types.BoolValue(settings.CacheDeveloperMode)
	data.CacheConsistentUptime = types.BoolValue(settings.CacheConsistentUptime)
	data.CacheMaxSize = types.Int64Value(settings.CacheMaxSize)
	data.CacheStatus = types.StringValue(settings.CacheStatus)
	data.CacheMaxAge = types.StringValue(settings.CacheMaxAge)
	data.CachePageAny = types.StringValue(settings.CachePageAny)
	data.CacheBrowser = types.StringValue(settings.CacheBrowser)
	data.CacheBypassOnCookie = types.BoolValue(settings.CacheBypassOnCookie)
	data.CacheCookie = types.StringValue(settings.CacheCookie)
	data.CacheArgs = types.BoolValue(settings.CacheArgs)
	data.CacheArg = types.StringValue(settings.CacheArg)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
