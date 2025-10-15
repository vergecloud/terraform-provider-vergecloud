// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// CacheSettingsDataSource provides access to cache settings for a domain.
type CacheSettingsDataSource struct {
	// SDK client root; all operations will be migrated to use this client.
	client *vergecloud.VergeCloud
}

// CacheSettingsDataSourceModel describes the data source data model.
type CacheSettingsDataSourceModel struct {
	DomainName            types.String `tfsdk:"domain_name"`
	CacheStatus           types.String `tfsdk:"cache_status"`
	CacheBrowser          types.String `tfsdk:"cache_browser"`
	CacheMaxAge           types.String `tfsdk:"cache_max_age"`
	CachePageAny          types.String `tfsdk:"cache_page_any"`
	CacheArg              types.String `tfsdk:"cache_arg"`
	CacheCookie           types.String `tfsdk:"cache_cookie"`
	CacheMaxSize          types.Int64  `tfsdk:"cache_max_size"`
	CacheArgs             types.Bool   `tfsdk:"cache_args"`
	CacheBypassOnCookie   types.Bool   `tfsdk:"cache_bypass_on_cookie"`
	CacheConsistentUptime types.Bool   `tfsdk:"cache_consistent_uptime"`
	CacheDeveloperMode    types.Bool   `tfsdk:"cache_developer_mode"`
}

// NewCacheSettingsDataSource creates a new cache settings data source.
func NewCacheSettingsDataSource() datasource.DataSource {
	return &CacheSettingsDataSource{}
}

// Metadata sets the data source type name.
func (d *CacheSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_cache_settings"
}

// Schema defines the schema for the cache settings data source.
func (d *CacheSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch cache settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch cache settings for.",
				Required:            true,
			},
			"cache_status": schema.StringAttribute{
				MarkdownDescription: "Cache status configuration.",
				Computed:            true,
			},
			"cache_browser": schema.StringAttribute{
				MarkdownDescription: "Browser cache configuration.",
				Computed:            true,
			},
			"cache_max_age": schema.StringAttribute{
				MarkdownDescription: "Cache max age configuration.",
				Computed:            true,
			},
			"cache_page_any": schema.StringAttribute{
				MarkdownDescription: "Cache page any configuration.",
				Computed:            true,
			},
			"cache_arg": schema.StringAttribute{
				MarkdownDescription: "Cache argument configuration.",
				Computed:            true,
			},
			"cache_cookie": schema.StringAttribute{
				MarkdownDescription: "Cache cookie configuration.",
				Computed:            true,
			},
			"cache_max_size": schema.Int64Attribute{
				MarkdownDescription: "Maximum cache size in bytes.",
				Computed:            true,
			},
			"cache_args": schema.BoolAttribute{
				MarkdownDescription: "Whether to cache arguments.",
				Computed:            true,
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				MarkdownDescription: "Whether to bypass cache on cookie.",
				Computed:            true,
			},
			"cache_consistent_uptime": schema.BoolAttribute{
				MarkdownDescription: "Whether cache consistent uptime is enabled.",
				Computed:            true,
			},
			"cache_developer_mode": schema.BoolAttribute{
				MarkdownDescription: "Whether cache developer mode is enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *CacheSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud SDK client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = sdk
}

// Read fetches cache settings data.
func (d *CacheSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoints for Cache Settings are finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Cache Settings Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
