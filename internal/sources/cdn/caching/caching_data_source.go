package caching

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &CachingDataSource{}

func NewCachingDataSource() datasource.DataSource {
	return &CachingDataSource{}
}

type CachingDataSource struct {
	client *client.Client
}

func (d *CachingDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_caching"
}

func (d *CachingDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a caching data source.",
		Attributes: map[string]schema.Attribute{
			"cache_developer_mode": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_consistent_uptime": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_max_size": schema.Int64Attribute{
				Computed:    true,
				Description: "Maximum size of cacheable content in bytes",
			},
			"cache_status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_max_age": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_page_any": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_browser": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				Computed:    true,
				Description: "Ignore default behavior in caching set-cookie header",
			},
			"cache_cookie": schema.StringAttribute{
				Computed:    true,
				Description: "Cookie variables to consider in cache (comma separated values)",
			},
			"cache_args": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the whole query string is part of the cache key, or only the arguments listed in `cache_arg`. Applies only when `cache_status` is `query_string`. It has no effect when `cache_status` is `off` or `uri`.  | `cache_args` | `cache_arg` | Cache key uses | |---|---|---| | `true` | any value | the whole query string (`cache_arg` is kept but ignored) | | `false` | `\"\"` | the whole query string | | `false` | `\"filter&sort\"` | only the `filter` and `sort` arguments |  `false` does not remove the query string from the cache key. To ignore the query string, set `cache_status` to `uri`. ",
			},
			"cache_arg": schema.StringAttribute{
				Computed:    true,
				Description: "Names of the query-string arguments to include in the cache key, separated by `&`. Used only when `cache_args` is `false` and `cache_status` is `query_string`; ignored otherwise. Requests that differ only in other arguments share a cache key only when `cache_args` is `false` and `cache_arg` is nonempty. ",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *CachingDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for caching: %s", err),
		)
		return
	}

	d.client = c
}

func (d *CachingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CachingModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/caching/%v", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading caching", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no caching.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read caching data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
