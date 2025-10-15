package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/components"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource = &CachePurgeResource{}
)

// NewCachePurgeResource creates a new cache purge resource.
func NewCachePurgeResource() resource.Resource {
	return &CachePurgeResource{}
}

// CachePurgeResource defines the resource implementation.
type CachePurgeResource struct {
	client *vergecloud.Caching
}

// CachePurgeResourceModel describes the resource data model.
type CachePurgeResourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	ID         types.String `tfsdk:"id"`
	PurgeType  types.String `tfsdk:"purge_type"`
	PurgeTags  types.List   `tfsdk:"purge_tags"`
	PurgeURLs  types.List   `tfsdk:"purge_urls"`
	Timestamp  types.String `tfsdk:"timestamp"`
}

// Metadata sets the resource type name.
func (r *CachePurgeResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_cache_purge"
}

// Schema defines the schema for the resource.
func (r *CachePurgeResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Cache purge operation for a domain. This resource triggers cache purging and tracks the operation.",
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
				MarkdownDescription: "Cache purge operation identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"purge_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Type of purge operation (all, tags, urls)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"purge_tags": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of cache tags to purge (required when purge_type is 'tags')",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"purge_urls": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of URLs to purge (required when purge_type is 'urls')",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"timestamp": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the purge operation was executed",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Configure configures the resource.
func (r *CachePurgeResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	// The provider stores the root *vergecloud.VergeCloud client in ResourceData.
	// This resource requires the Caching service, so we extract it from the root client.
	root, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = root.Caching
}

// Create creates a new cache purge resource.
func (r *CachePurgeResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data CachePurgeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Validate purge configuration
	if err := r.validatePurgeConfiguration(&data); err != nil {
		resp.Diagnostics.AddError(
			"Invalid Configuration",
			fmt.Sprintf("Cache purge configuration is invalid: %s", err),
		)
		return
	}

	// Build request body
	requestBody := r.buildCachePurgeRequest(&data)

	_, err := r.client.Purge(
		ctx,
		data.DomainName.ValueString(),
		components.CachingPurge{
			Purge: requestBody["purge"].(string),
		},
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to execute cache purge, got error: %s", err),
		)

		return
	}

	// Set computed values
	data.ID = types.StringValue(
		fmt.Sprintf("%s-%d", data.DomainName.ValueString(), time.Now().Unix()),
	)
	data.Timestamp = types.StringValue(time.Now().UTC().Format(time.RFC3339))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads the cache purge resource.
func (r *CachePurgeResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data CachePurgeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Cache purge is a one-time operation, so we just keep the state as-is
	// The resource represents the fact that a purge was executed at a specific time

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates the cache purge resource.
func (r *CachePurgeResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// Cache purge operations cannot be updated - they require replacement
	// This should not be called due to RequiresReplace plan modifiers
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"Cache purge operations cannot be updated. Changes require resource replacement.",
	)
}

// Delete deletes the cache purge resource.
func (r *CachePurgeResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Cache purge is a one-time operation, so deletion just removes it from state
	// No API call is needed
}

// Helper methods

// validatePurgeConfiguration validates the purge configuration.
func (r *CachePurgeResource) validatePurgeConfiguration(data *CachePurgeResourceModel) error {
	purgeType := data.PurgeType.ValueString()

	switch purgeType {
	case "all":
		// No additional validation needed for "all" purge
		return nil
	case "tags":
		if data.PurgeTags.IsNull() || len(data.PurgeTags.Elements()) == 0 {
			return fmt.Errorf("purge_tags is required when purge_type is 'tags'")
		}
		return nil
	case "urls":
		if data.PurgeURLs.IsNull() || len(data.PurgeURLs.Elements()) == 0 {
			return fmt.Errorf("purge_urls is required when purge_type is 'urls'")
		}
		return nil
	default:
		return fmt.Errorf("invalid purge_type '%s'. Must be one of: all, tags, urls", purgeType)
	}
}

// buildCachePurgeRequest builds the request body for cache purge API calls.
func (r *CachePurgeResource) buildCachePurgeRequest(
	data *CachePurgeResourceModel,
) map[string]interface{} {
	request := map[string]interface{}{
		"purge": data.PurgeType.ValueString(),
	}

	if !data.PurgeTags.IsNull() && len(data.PurgeTags.Elements()) > 0 {
		var tags []string
		data.PurgeTags.ElementsAs(context.Background(), &tags, false)
		request["purge_tags"] = tags
	}

	if !data.PurgeURLs.IsNull() && len(data.PurgeURLs.Elements()) > 0 {
		var urls []string
		data.PurgeURLs.ElementsAs(context.Background(), &urls, false)
		request["purge_urls"] = urls
	}

	return request
}
