package caching

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &CachingResource{}
var _ resource.ResourceWithImportState = &CachingResource{}

func NewCachingResource() resource.Resource {
	return &CachingResource{}
}

type CachingResource struct {
	client *client.Client
}

func (r *CachingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_caching"
}

func (r *CachingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a caching resource.",
		Attributes: map[string]schema.Attribute{
			"cache_developer_mode": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_consistent_uptime": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_max_size": schema.Int64Attribute{
				Computed:    true,
				Optional:    true,
				Description: "Maximum size of cacheable content in bytes",
			},
			"cache_status": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_max_age": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cache_page_any": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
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
			"cache_cookie": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Cookie variables to consider in cache (comma separated values)",
			},
			"cache_args": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether the whole query string is part of the cache key, or only the arguments listed in `cache_arg`. Applies only when `cache_status` is `query_string`. It has no effect when `cache_status` is `off` or `uri`.  | `cache_args` | `cache_arg` | Cache key uses | |---|---|---| | `true` | any value | the whole query string (`cache_arg` is kept but ignored) | | `false` | `\"\"` | the whole query string | | `false` | `\"filter&sort\"` | only the `filter` and `sort` arguments |  `false` does not remove the query string from the cache key. To ignore the query string, set `cache_status` to `uri`. ",
			},
			"cache_arg": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Names of the query-string arguments to include in the cache key, separated by `&`. Used only when `cache_args` is `false` and `cache_status` is `query_string`; ignored otherwise. Requests that differ only in other arguments share a cache key only when `cache_args` is `false` and `cache_arg` is nonempty. ",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *CachingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for caching: %s", err),
		)
		return
	}

	r.client = c
}

func (r *CachingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CachingModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/caching/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating caching", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, false)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the caching create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh caching", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created caching resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CachingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CachingModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/caching/%v", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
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
		// An empty body or empty list: the resource no longer exists.
		resp.State.RemoveResource(ctx)
		return
	}

	state.FromReadMap(result, false)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refresh reads the caching back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *CachingResource) refresh(ctx context.Context, m *CachingModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/caching/%v", url.PathEscape(m.Domain.ValueString())), nil)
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

func (r *CachingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CachingModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/caching/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating caching", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, false)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the caching update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh caching", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated caching resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CachingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *CachingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
