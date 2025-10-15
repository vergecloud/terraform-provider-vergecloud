package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &PageRuleResource{}
	_ resource.ResourceWithImportState = &PageRuleResource{}
)

// NewPageRuleResource creates a new page rule resource.
func NewPageRuleResource() resource.Resource {
	return &PageRuleResource{}
}

// PageRuleResource defines the resource implementation.
type PageRuleResource struct {
	// SDK client root; all operations will be migrated to use this client.
	client *vergecloud.VergeCloud
}

// PageRuleResourceModel describes the resource data model.
type PageRuleResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	DomainName         types.String `tfsdk:"domain_name"`
	URL                types.String `tfsdk:"url"`
	CacheLevel         types.String `tfsdk:"cache_level"`
	CacheMaxAge        types.String `tfsdk:"cache_max_age"`
	CacheBrowser       types.String `tfsdk:"cache_browser"`
	CorsHeader         types.String `tfsdk:"cors_header"`
	RewriteURL         types.String `tfsdk:"rewrite_url"`
	LoadBalancer       types.String `tfsdk:"load_balancer"`
	Status             types.Bool   `tfsdk:"status"`
	OriginCacheControl types.Bool   `tfsdk:"origin_cache_control"`
	WAFStatus          types.Bool   `tfsdk:"waf_status"`
}

// Metadata sets the resource type name.
func (r *PageRuleResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_page_rule"
}

// Schema returns the schema for the page rule resource.
func (r *PageRuleResource) Schema(
	_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Page rule resource for VergeCloud CDN",
		Attributes:          r.buildPageRuleAttributes(),
	}
}

// Configure configures the page rule resource.
func (r *PageRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud SDK client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	r.client = sdk
}

// Create creates a page rule in the API.
func (r *PageRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	// Until the vergecloud-go SDK endpoints for Page Rules are finalized, creation is not yet implemented.
	resp.Diagnostics.AddError(
		"Page Rule Create Pending SDK Migration",
		"The Create operation for page rules is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// Read reads a page rule from the API.
func (r *PageRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoints for Page Rules are finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Page Rule Read Pending SDK Migration",
		"The Read operation for page rules is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// Update updates a page rule in the API.
func (r *PageRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// Until the vergecloud-go SDK endpoints for Page Rules are finalized, update is not yet implemented.
	resp.Diagnostics.AddError(
		"Page Rule Update Pending SDK Migration",
		"The Update operation for page rules is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// Delete deletes a page rule from the API.
func (r *PageRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Until the vergecloud-go SDK endpoints for Page Rules are finalized, delete is not yet implemented.
	resp.Diagnostics.AddError(
		"Page Rule Delete Pending SDK Migration",
		"The Delete operation for page rules is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// ImportState imports a page rule from the API.
func (r *PageRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:page_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:page_rule_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapPageRuleToModel maps a PageRule API response to the Terraform model.
// Mapping helpers removed: pending SDK migration, CRUD operations currently surface diagnostics.

// buildPageRuleBasicAttributes creates the basic attributes for the page rule schema.
func (r *PageRuleResource) buildPageRuleBasicAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Page rule identifier",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"domain_name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Domain name",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"url": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "URL pattern for the page rule",
		},
		"status": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
			MarkdownDescription: "Whether the page rule is enabled",
		},
	}
}

// buildPageRuleCacheAttributes creates the cache-related attributes for the page rule schema.
func (r *PageRuleResource) buildPageRuleCacheAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cache_level": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Cache level (bypass, basic, simplified, aggressive, cache_everything)",
		},
		"cache_max_age": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Cache max age (e.g., '1h', '1d', '1w')",
		},
		"cache_browser": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Browser cache TTL",
		},
		"origin_cache_control": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Respect origin cache control headers",
		},
	}
}

// buildPageRuleOtherAttributes creates the other attributes for the page rule schema.
func (r *PageRuleResource) buildPageRuleOtherAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"waf_status": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Enable WAF for this page rule",
		},
		"cors_header": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "CORS header configuration",
		},
		"rewrite_url": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "URL rewrite pattern",
		},
		"load_balancer": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Load balancer ID to use for this page rule",
		},
	}
}

// buildPageRuleAttributes creates the attributes for the page rule schema.
func (r *PageRuleResource) buildPageRuleAttributes() map[string]schema.Attribute {
	attributes := make(map[string]schema.Attribute)

	// Merge all attribute groups
	for k, v := range r.buildPageRuleBasicAttributes() {
		attributes[k] = v
	}

	for k, v := range r.buildPageRuleCacheAttributes() {
		attributes[k] = v
	}

	for k, v := range r.buildPageRuleOtherAttributes() {
		attributes[k] = v
	}

	return attributes
}
