package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &PageRuleResource{}
var _ resource.ResourceWithImportState = &PageRuleResource{}

func NewPageRuleResource() resource.Resource {
	return &PageRuleResource{}
}

// PageRuleResource defines the resource implementation.
type PageRuleResource struct {
	client *client.Client
}

// PageRuleResourceModel describes the resource data model.
type PageRuleResourceModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	URL        types.String `tfsdk:"url"`
	Status     types.Bool   `tfsdk:"status"`

	// Cache settings
	CacheLevel          types.String `tfsdk:"cache_level"`
	CacheMaxAge         types.String `tfsdk:"cache_max_age"`
	CacheBrowser        types.String `tfsdk:"cache_browser"`
	OriginCacheControl  types.Bool   `tfsdk:"origin_cache_control"`

	// Security settings
	WAFStatus types.Bool `tfsdk:"waf_status"`

	// Other settings
	CorsHeader   types.String `tfsdk:"cors_header"`
	RewriteURL   types.String `tfsdk:"rewrite_url"`
	LoadBalancer types.String `tfsdk:"load_balancer"`
}

func (r *PageRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_page_rule"
}

func (r *PageRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Page rule resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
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

			// Cache settings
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

			// Security settings
			"waf_status": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Enable WAF for this page rule",
			},

			// Other settings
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
		},
	}
}

func (r *PageRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *PageRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data PageRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreatePageRuleRequest{
		URL:                 data.URL.ValueString(),
		Status:              data.Status.ValueBool(),
		CacheLevel:          data.CacheLevel.ValueString(),
		CacheMaxAge:         data.CacheMaxAge.ValueString(),
		CacheBrowser:        data.CacheBrowser.ValueString(),
		OriginCacheControl:  data.OriginCacheControl.ValueBool(),
		WAFStatus:           data.WAFStatus.ValueBool(),
		CorsHeader:          data.CorsHeader.ValueString(),
		RewriteURL:          data.RewriteURL.ValueString(),
		LoadBalancer:        data.LoadBalancer.ValueString(),
	}

	// Call API
	var pageRule models.PageRule
	path := r.client.BuildPath("/v1/page-rules/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &pageRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create page rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapPageRuleToModel(ctx, &pageRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PageRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PageRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get page rule from API
	var pageRule models.PageRule
	path := r.client.BuildPath("/v1/page-rules/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &pageRule)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read page rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapPageRuleToModel(ctx, &pageRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PageRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data PageRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	status := data.Status.ValueBool()
	originCacheControl := data.OriginCacheControl.ValueBool()
	wafStatus := data.WAFStatus.ValueBool()

	updateReq := models.UpdatePageRuleRequest{
		URL:                 data.URL.ValueString(),
		Status:              &status,
		CacheLevel:          data.CacheLevel.ValueString(),
		CacheMaxAge:         data.CacheMaxAge.ValueString(),
		CacheBrowser:        data.CacheBrowser.ValueString(),
		OriginCacheControl:  &originCacheControl,
		WAFStatus:           &wafStatus,
		CorsHeader:          data.CorsHeader.ValueString(),
		RewriteURL:          data.RewriteURL.ValueString(),
		LoadBalancer:        data.LoadBalancer.ValueString(),
	}

	// Call API
	var pageRule models.PageRule
	path := r.client.BuildPath("/v1/page-rules/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &pageRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update page rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapPageRuleToModel(ctx, &pageRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PageRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data PageRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete page rule via API
	path := r.client.BuildPath("/v1/page-rules/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete page rule, got error: %s", err))
		return
	}
}

func (r *PageRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: domain_name:page_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:page_rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapPageRuleToModel maps a PageRule API response to the Terraform model
func (r *PageRuleResource) mapPageRuleToModel(ctx context.Context, pr *models.PageRule, data *PageRuleResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(pr.ID)
	data.URL = types.StringValue(pr.URL)
	data.Status = types.BoolValue(pr.Status)
	data.CacheLevel = types.StringValue(pr.CacheLevel)
	data.CacheMaxAge = types.StringValue(pr.CacheMaxAge)
	data.CacheBrowser = types.StringValue(pr.CacheBrowser)
	data.OriginCacheControl = types.BoolValue(pr.OriginCacheControl)
	data.WAFStatus = types.BoolValue(pr.WAFStatus)
	data.CorsHeader = types.StringValue(pr.CorsHeader)
	data.RewriteURL = types.StringValue(pr.RewriteURL)
	data.LoadBalancer = types.StringValue(pr.LoadBalancer)
}
