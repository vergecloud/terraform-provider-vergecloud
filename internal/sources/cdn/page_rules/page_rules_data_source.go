package page_rules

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

var _ datasource.DataSource = &PageRulesDataSource{}

func NewPageRulesDataSource() datasource.DataSource {
	return &PageRulesDataSource{}
}

type PageRulesDataSource struct {
	client *client.Client
}

func (d *PageRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_page_rules"
}

func (d *PageRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a page_rules data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"domain_id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"seq": schema.Int64Attribute{
				Computed:    true,
				Description: "Order of the page-rule",
			},
			"is_protected": schema.BoolAttribute{
				Computed:    true,
				Description: "Protected records cannot be modified or deleted by user.",
			},
			"url": schema.StringAttribute{
				Computed:    true,
				Description: "URL pattern of target pages",
			},
			"cache_level": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"waf_status": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"acceleration": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status":     schema.StringAttribute{Computed: true},
					"extensions": schema.ListAttribute{Computed: true, ElementType: types.StringType},
				},

				Description: "",
			},
			"slink_status": schema.BoolAttribute{
				Computed:    true,
				Description: "Secure link is enabled or not",
			},
			"status": schema.BoolAttribute{
				Computed:    true,
				Description: "Is the page-rule enabled?",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_max_age": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_any": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_cookie": schema.StringAttribute{
				Computed:    true,
				Description: "Cookie variables to consider in cache (comma separated values)",
			},
			"cache_by_device_type": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_args": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the whole query string is part of the cache key, or only the arguments listed in `cache_arg`. Applies only when `cache_level` is `query_string`. It has no effect when `cache_level` is `off` or `uri`.  | `cache_args` | `cache_arg` | Cache key uses | |---|---|---| | `true` | any value | the whole query string (`cache_arg` is kept but ignored) | | `false` | `\"\"` | the whole query string | | `false` | `\"filter&sort\"` | only the `filter` and `sort` arguments |  `false` does not remove the query string from the cache key. To ignore the query string, set `cache_level` to `uri`. ",
			},
			"cache_arg": schema.StringAttribute{
				Computed:    true,
				Description: "Names of the query-string arguments to include in the cache key, separated by `&`. Used only when `cache_args` is `false` and `cache_level` is `query_string`; ignored otherwise. Requests that differ only in other arguments share a cache key only when `cache_args` is `false` and `cache_arg` is nonempty. ",
			},
			"cache_browser": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				Computed:    true,
				Description: "Ignore default behavior in caching set-cookie header",
			},
			"cache_ignore_vary": schema.BoolAttribute{
				Computed:    true,
				Description: "Ignore default behavior in caching vary header",
			},
			"origin_cache_control": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"cors_header": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"rewrite_url": schema.StringAttribute{
				Computed:    true,
				Description: "You cannot combine rewrite with redirect and secure link",
			},
			"slink_secret": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"slink_md5": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"load_balancer": schema.StringAttribute{
				Computed:    true,
				Description: "Name or ID of the load balancer",
			},
			"edge_compute_id": schema.StringAttribute{
				Computed:    true,
				Description: "UUID of an edge compute. Send null to clear it, or omit the field to keep the current value. This field is in `alpha` version.",
			},
			"image_resize": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status":     schema.StringAttribute{Computed: true},
					"height_by":  schema.StringAttribute{Computed: true},
					"width_by":   schema.StringAttribute{Computed: true},
					"mode":       schema.StringAttribute{Computed: true},
					"mode_by":    schema.StringAttribute{Computed: true},
					"quality_by": schema.StringAttribute{Computed: true},
				},

				Description: "",
			},
			"set_upstream_timeout": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"connect_timeout": schema.Int64Attribute{Computed: true},
					"read_timeout":    schema.Int64Attribute{Computed: true},
					"send_timeout":    schema.Int64Attribute{Computed: true},
				},

				Description: "",
			},
			"req_custom_headers": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Computed: true},
						"value": schema.StringAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"res_custom_headers": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Computed: true},
						"value": schema.StringAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"req_hide_headers": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"res_hide_headers": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"change_host_header_for_cname_records": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"redirect": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"enable":      schema.BoolAttribute{Computed: true},
					"status_code": schema.Int64Attribute{Computed: true},
					"url":         schema.StringAttribute{Computed: true},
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

func (d *PageRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for page_rules: %s", err),
		)
		return
	}

	d.client = c
}

func (d *PageRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config PageRulesModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/page-rules/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading page_rules", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no page_rules.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read page_rules data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
