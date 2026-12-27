package page_rules

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &PageRulesResource{}
var _ resource.ResourceWithImportState = &PageRulesResource{}

func NewPageRulesResource() resource.Resource {
	return &PageRulesResource{}
}

type PageRulesResource struct {
	client *client.Client
}

func (r *PageRulesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_page_rules"
}

func (r *PageRulesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a page_rules resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"domain_id": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"seq": schema.Int64Attribute{
				Computed:    true,
				Optional:    true,
				Description: "Order of the page-rule",
			},
			"is_protected": schema.BoolAttribute{
				Computed:    true,
				Description: "Protected records cannot be modified or deleted by user.",
			},
			"url": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "URL pattern of target pages",
			},
			"cache_level": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"waf_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"acceleration": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"status":     schema.StringAttribute{Optional: true, Computed: true},
					"extensions": schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType},
				},

				Description: "",
			},
			"slink_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Secure link is enabled or not",
			},
			"status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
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
				Optional:    true,
				Description: "",
			},
			"cache_any": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_cookie": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Cookie variables to consider in cache (comma separated values)",
			},
			"cache_by_device_type": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_args": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether the whole query string is part of the cache key, or only the arguments listed in `cache_arg`. Applies only when `cache_level` is `query_string`. It has no effect when `cache_level` is `off` or `uri`.  | `cache_args` | `cache_arg` | Cache key uses | |---|---|---| | `true` | any value | the whole query string (`cache_arg` is kept but ignored) | | `false` | `\"\"` | the whole query string | | `false` | `\"filter&sort\"` | only the `filter` and `sort` arguments |  `false` does not remove the query string from the cache key. To ignore the query string, set `cache_level` to `uri`. ",
			},
			"cache_arg": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Names of the query-string arguments to include in the cache key, separated by `&`. Used only when `cache_args` is `false` and `cache_level` is `query_string`; ignored otherwise. Requests that differ only in other arguments share a cache key only when `cache_args` is `false` and `cache_arg` is nonempty. ",
			},
			"cache_browser": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_bypass_on_cookie": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Ignore default behavior in caching set-cookie header",
			},
			"cache_ignore_vary": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Ignore default behavior in caching vary header",
			},
			"origin_cache_control": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cors_header": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"rewrite_url": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "You cannot combine rewrite with redirect and secure link",
			},
			"slink_secret": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"slink_md5": schema.ListAttribute{
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"load_balancer": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Name or ID of the load balancer",
			},
			"edge_compute_id": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "UUID of an edge compute. Send null to clear it, or omit the field to keep the current value. This field is in `alpha` version.",
			},
			"image_resize": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"status":     schema.StringAttribute{Optional: true, Computed: true},
					"height_by":  schema.StringAttribute{Optional: true, Computed: true},
					"width_by":   schema.StringAttribute{Optional: true, Computed: true},
					"mode":       schema.StringAttribute{Optional: true, Computed: true},
					"mode_by":    schema.StringAttribute{Optional: true, Computed: true},
					"quality_by": schema.StringAttribute{Optional: true, Computed: true},
				},

				Description: "",
			},
			"set_upstream_timeout": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"connect_timeout": schema.Int64Attribute{Optional: true, Computed: true},
					"read_timeout":    schema.Int64Attribute{Optional: true, Computed: true},
					"send_timeout":    schema.Int64Attribute{Optional: true, Computed: true},
				},

				Description: "",
			},
			"req_custom_headers": schema.ListNestedAttribute{
				Computed: true,
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Optional: true, Computed: true},
						"value": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "",
			},
			"res_custom_headers": schema.ListNestedAttribute{
				Computed: true,
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Optional: true, Computed: true},
						"value": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "",
			},
			"req_hide_headers": schema.ListAttribute{
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"res_hide_headers": schema.ListAttribute{
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"change_host_header_for_cname_records": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"redirect": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"enable":      schema.BoolAttribute{Optional: true, Computed: true},
					"status_code": schema.Int64Attribute{Optional: true, Computed: true},
					"url":         schema.StringAttribute{Optional: true, Computed: true},
				},

				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *PageRulesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for page_rules: %s", err),
		)
		return
	}

	r.client = c
}

func (r *PageRulesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PageRulesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/page-rules/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating page_rules", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the page_rules create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh page_rules", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing page_rules ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created page_rules resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PageRulesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state PageRulesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/page-rules/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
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
		// An empty body or empty list: the resource no longer exists.
		resp.State.RemoveResource(ctx)
		return
	}

	state.FromReadMap(result, false)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refresh reads the page_rules back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *PageRulesResource) refresh(ctx context.Context, m *PageRulesModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/page-rules/%v/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
	if err != nil {
		return err
	}
	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromReadMap(result, true)
	}
	return err
}

func (r *PageRulesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan PageRulesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PUT", fmt.Sprintf("/page-rules/%v/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating page_rules", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the page_rules update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh page_rules", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated page_rules resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PageRulesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PageRulesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/page-rules/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting page_rules", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted page_rules resource")
}

func (r *PageRulesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
