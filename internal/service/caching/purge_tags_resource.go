package caching

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var (
	_ resource.Resource                = &purgeTagsResource{}
	_ resource.ResourceWithImportState = &purgeTagsResource{}
)

func PurgeTagsResource() resource.Resource {
	return &purgeTagsResource{}
}

type purgeTagsResource struct {
	client *client.Client
}

type PurgeTagsResourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	ID         types.String `tfsdk:"id"`
	Tag        types.String `tfsdk:"tag"`
}

func (r *purgeTagsResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_purge_tags"
}

func (r *purgeTagsResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Purges cache by a single tag (Professional plan or higher required)",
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
				MarkdownDescription: "Purge request ID (domain:tag)",
			},
			"tag": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Cache tag to purge (32 chars or less, ASCII only)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *purgeTagsResource) Configure(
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

func (r *purgeTagsResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data PurgeTagsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	tag := data.Tag.ValueString()

	_, _, err := r.client.SDK().
		CachingAPI.
		PurgeTagsDestroy(ctx, domain).
		Tag(tag).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error purging tag",
			fmt.Sprintf("Could not purge tag: %s", err.Error()),
		)
		return
	}

	data.ID = types.StringValue(domain + ":" + tag)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *purgeTagsResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data PurgeTagsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Note: Cache purge is fire-and-forget; no status check endpoint
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *purgeTagsResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data PurgeTagsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Purge tags cannot be updated; only recreated via Create
	resp.Diagnostics.AddError(
		"Not Supported",
		"Purge tag requests cannot be updated; recreate the resource to issue a new purge",
	)
}

func (r *purgeTagsResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Purge tags is fire-and-forget; no deletion operation
}

func (r *purgeTagsResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
