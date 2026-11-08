package delivery

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

const (
	// defaultCacheMaxSizeBytes is the API default max cacheable object size (100 MiB).
	defaultCacheMaxSizeBytes = 104857600
)

var (
	_ resource.Resource                = &cacheSettingsResource{}
	_ resource.ResourceWithImportState = &cacheSettingsResource{}
)

func CacheSettingsResource() resource.Resource {
	return &cacheSettingsResource{}
}

type cacheSettingsResource struct {
	client *client.Client
}

// CacheSettingsResourceModel is Terraform state for vergecloud_cache_settings.
type CacheSettingsResourceModel struct {
	ID                    types.String `tfsdk:"id"`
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

func (r *cacheSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_cache_settings"
}

func (r *cacheSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "CDN cache settings for a domain. Creates and updates use PATCH on `/cdn/v1/caching/{domain}`. " +
			"**Destroy** only removes the resource from Terraform state; it does **not** call the API, so the current cache settings in the control plane are left as-is. " +
			"(A remote reset on destroy can fail with plan or billing errors such as HTTP 402.)",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name whose cache settings are managed.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always set to `domain_name` (singleton resource per domain).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"cache_developer_mode": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "When true, edge caching is effectively bypassed for quick iteration.",
			},
			"cache_consistent_uptime": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Serve stale cache when the origin is unavailable.",
			},
			"cache_max_size": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(defaultCacheMaxSizeBytes),
				MarkdownDescription: "Maximum cacheable response body size in bytes (sent as a JSON number on PATCH).",
			},
			"cache_status": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("off"),
				MarkdownDescription: "Cache key granularity: `off`, `uri`, or `query_string`.",
			},
			"cache_max_age": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("0s"),
				MarkdownDescription: "Edge cache TTL for responses (duration token such as `0s`, `1h`).",
			},
			"cache_page_any": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("0s"),
				MarkdownDescription: "Edge cache TTL for other cacheable status codes.",
			},
			"cache_browser": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("default"),
				MarkdownDescription: "Browser cache TTL (`default` or a duration token).",
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Bypass cache when matching cookies are present.",
			},
			"cache_cookie": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				MarkdownDescription: "Cookie names that affect the cache key (comma-separated).",
			},
			"cache_args": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether query parameters affect the cache key.",
			},
			"cache_arg": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				MarkdownDescription: "When `cache_args` is true, query parameters to include (`&`-separated, e.g. `filter&sort`).",
			},
		},
	}
}

func (r *cacheSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			tfhelper.CreateClientTypeErrorMessage(req.ProviderData),
		)
		return
	}

	r.client = c
}

func (r *cacheSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data CacheSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.patchAndRefresh(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	data.ID = types.StringValue(data.DomainName.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cacheSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data CacheSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.refreshFromAPI(ctx, &data); err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	data.ID = types.StringValue(data.DomainName.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cacheSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data CacheSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.patchAndRefresh(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	data.ID = types.StringValue(data.DomainName.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cacheSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
}

func (r *cacheSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *cacheSettingsResource) patchAndRefresh(
	ctx context.Context,
	data *CacheSettingsResourceModel,
) error {
	path := r.client.BuildPath("/cdn/v1/caching/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	body := cacheSettingsResourceModelToAPI(data)
	if err := r.client.Patch(ctx, path, body, nil); err != nil {
		return fmt.Errorf("unable to update cache settings: %w", err)
	}

	return r.refreshFromAPI(ctx, data)
}

func (r *cacheSettingsResource) refreshFromAPI(
	ctx context.Context,
	data *CacheSettingsResourceModel,
) error {
	path := r.client.BuildPath("/cdn/v1/caching/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var s models.CacheSettings
	if err := r.client.Get(ctx, path, &s); err != nil {
		return fmt.Errorf("unable to read cache settings: %w", err)
	}

	cacheSettingsAPIToResourceModel(&s, data)
	return nil
}

func cacheSettingsResourceModelToAPI(data *CacheSettingsResourceModel) models.CacheSettings {
	return models.CacheSettings{
		CacheDeveloperMode:    data.CacheDeveloperMode.ValueBool(),
		CacheConsistentUptime: data.CacheConsistentUptime.ValueBool(),
		CacheMaxSize:          data.CacheMaxSize.ValueInt64(),
		CacheStatus:           data.CacheStatus.ValueString(),
		CacheMaxAge:           data.CacheMaxAge.ValueString(),
		CachePageAny:          data.CachePageAny.ValueString(),
		CacheBrowser:          data.CacheBrowser.ValueString(),
		CacheBypassOnCookie:   data.CacheBypassOnCookie.ValueBool(),
		CacheCookie:           data.CacheCookie.ValueString(),
		CacheArgs:             data.CacheArgs.ValueBool(),
		CacheArg:              data.CacheArg.ValueString(),
	}
}

func cacheSettingsAPIToResourceModel(s *models.CacheSettings, data *CacheSettingsResourceModel) {
	data.CacheDeveloperMode = types.BoolValue(s.CacheDeveloperMode)
	data.CacheConsistentUptime = types.BoolValue(s.CacheConsistentUptime)
	data.CacheMaxSize = types.Int64Value(s.CacheMaxSize)
	data.CacheStatus = types.StringValue(s.CacheStatus)
	data.CacheMaxAge = types.StringValue(s.CacheMaxAge)
	data.CachePageAny = types.StringValue(s.CachePageAny)
	data.CacheBrowser = types.StringValue(s.CacheBrowser)
	data.CacheBypassOnCookie = types.BoolValue(s.CacheBypassOnCookie)
	data.CacheCookie = types.StringValue(s.CacheCookie)
	data.CacheArgs = types.BoolValue(s.CacheArgs)
	data.CacheArg = types.StringValue(s.CacheArg)
}
