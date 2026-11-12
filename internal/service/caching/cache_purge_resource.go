package caching

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var (
	_ resource.Resource                = &cachePurgeResource{}
	_ resource.ResourceWithImportState = &cachePurgeResource{}
)

func CachePurgeResource() resource.Resource {
	return &cachePurgeResource{}
}

type cachePurgeResource struct {
	client *client.Client
}

type CachePurgeResourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	ID         types.String `tfsdk:"id"`
	PurgeType  types.String `tfsdk:"purge_type"`
	PurgeUrls  types.List   `tfsdk:"purge_urls"`
}

func (r *cachePurgeResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_cache_purge"
}

func (r *cachePurgeResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Purges cache for a domain (all or by specific URLs)",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Purge request ID (timestamp-based)",
			},
			"purge_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Purge type: 'all' for entire cache, 'individual' for specific URLs",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"purge_urls": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "URLs to purge (required when purge_type is 'individual')",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *cachePurgeResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected resource configuration type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	r.client = client
}

func (r *cachePurgeResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data CachePurgeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	purgeType := data.PurgeType.ValueString()

	purge := cdn.NewCachingPurge(purgeType)

	if !data.PurgeUrls.IsNull() {
		var urls []types.String
		resp.Diagnostics.Append(data.PurgeUrls.ElementsAs(ctx, &urls, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(urls) > 0 {
			urlStrings := make([]string, len(urls))
			for i, u := range urls {
				urlStrings[i] = u.ValueString()
			}
			purge.SetPurgeUrls(urlStrings)
		}
	}

	_, _, err := r.client.SDK().
		CachingAPI.
		CachingPurge(ctx, domain).
		CachingPurge(*purge).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error purging cache",
			fmt.Sprintf("Could not purge cache: %s", err.Error()),
		)
		return
	}

	data.ID = types.StringValue(domain + ":purge")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cachePurgeResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data CachePurgeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Note: Cache purge is fire-and-forget; no status check endpoint
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cachePurgeResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data CachePurgeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Cache purge cannot be updated; only recreated via Create
	resp.Diagnostics.AddError(
		"Not Supported",
		"Cache purge requests cannot be updated; recreate the resource to issue a new purge",
	)
}

func (r *cachePurgeResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Cache purge is fire-and-forget; no deletion operation
}

func (r *cachePurgeResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
