package delivery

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

var (
	_ resource.Resource                = &pageRuleResource{}
	_ resource.ResourceWithImportState = &pageRuleResource{}
)

func PageRuleResource() resource.Resource {
	return &pageRuleResource{}
}

type pageRuleResource struct {
	client *client.Client
}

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

func (r *pageRuleResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_page_rule"
}

func (r *pageRuleResource) Schema(
	_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Page rule resource for VergeCloud CDN",
		Attributes:          r.buildPageRuleAttributes(),
	}
}

func (r *pageRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

func (r *pageRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data PageRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	originCacheControl := data.OriginCacheControl.ValueBool()
	wafStatus := data.WAFStatus.ValueBool()

	createReq := models.CreatePageRuleRequest{
		URL:                data.URL.ValueString(),
		Status:             data.Status.ValueBool(),
		CacheLevel:         data.CacheLevel.ValueString(),
		CacheMaxAge:        data.CacheMaxAge.ValueString(),
		CacheBrowser:       data.CacheBrowser.ValueString(),
		OriginCacheControl: &originCacheControl,
		WAFStatus:          &wafStatus,
		CorsHeader:         data.CorsHeader.ValueString(),
		RewriteURL:         data.RewriteURL.ValueString(),
		LoadBalancer:       pageRuleOptionalStringPtr(data.LoadBalancer.ValueString()),
	}

	// Call API
	var pageRule models.PageRule

	path := r.client.BuildPath(
		"/cdn/v1/page-rules/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &pageRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create page rule, got error: %s", err),
		)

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

func (r *pageRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data PageRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var pageRule models.PageRule

	path := r.client.BuildPath(
		"/cdn/v1/page-rules/{domain}/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	if err := r.client.Get(ctx, path, &pageRule); err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read page rule, got error: %s", err),
		)

		return
	}

	r.mapPageRuleToModel(ctx, &pageRule, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *pageRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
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
		URL:                data.URL.ValueString(),
		Status:             &status,
		CacheLevel:         data.CacheLevel.ValueString(),
		CacheMaxAge:        data.CacheMaxAge.ValueString(),
		CacheBrowser:       data.CacheBrowser.ValueString(),
		OriginCacheControl: &originCacheControl,
		WAFStatus:          &wafStatus,
		CorsHeader:         data.CorsHeader.ValueString(),
		RewriteURL:         data.RewriteURL.ValueString(),
		LoadBalancer:       pageRuleOptionalStringPtr(data.LoadBalancer.ValueString()),
	}

	// Call API
	var pageRule models.PageRule

	path := r.client.BuildPath(
		"/cdn/v1/page-rules/{domain}/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Put(ctx, path, updateReq, &pageRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update page rule, got error: %s", err),
		)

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

func (r *pageRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data PageRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete page rule via API
	path := r.client.BuildPath(
		"/cdn/v1/page-rules/{domain}/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete page rule, got error: %s", err),
		)

		return
	}
}

func (r *pageRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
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

func (r *pageRuleResource) mapPageRuleToModel(
	_ context.Context,
	pr *models.PageRule,
	data *PageRuleResourceModel,
	_ *diag.Diagnostics,
) {
	data.ID = types.StringValue(pr.ID)
	data.URL = types.StringValue(pr.URL)
	data.Status = types.BoolValue(pr.Status)
	data.CacheLevel = types.StringValue(pr.CacheLevel)
	data.CacheMaxAge = types.StringValue(pr.CacheMaxAge)
	data.CacheBrowser = types.StringValue(pr.CacheBrowser)
	data.OriginCacheControl = types.BoolValue(pr.OriginCacheControl)
	data.WAFStatus = types.BoolValue(pr.WAFStatus)
	data.CorsHeader = types.StringValue(pageRuleNormalizeString(pr.CorsHeader))
	data.RewriteURL = types.StringValue(pageRuleNormalizeString(pr.RewriteURL))
	data.LoadBalancer = pageRuleTypesStringFromOptionalPtr(pr.LoadBalancer)
}

func pageRuleNormalizeString(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

func pageRuleOptionalStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	v := s

	return &v
}

func pageRuleTypesStringFromOptionalPtr(p *string) types.String {
	if p == nil {
		return types.StringNull()
	}

	return types.StringValue(*p)
}

func (r *pageRuleResource) buildPageRuleBasicAttributes() map[string]schema.Attribute {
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

func (r *pageRuleResource) buildPageRuleCacheAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cache_level": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Cache level: off, uri, or query_string (CDN page-rule API)",
		},
		"cache_max_age": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Cache max age (e.g., '1h', '1d', '1w')",
		},
		"cache_browser": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Browser cache TTL",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"origin_cache_control": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Respect origin cache control headers",
		},
	}
}

func (r *pageRuleResource) buildPageRuleOtherAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"waf_status": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Enable WAF for this page rule",
		},
		"cors_header": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "CORS header configuration",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"rewrite_url": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "URL rewrite pattern",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"load_balancer": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Load balancer ID to use for this page rule",
		},
	}
}

func (r *pageRuleResource) buildPageRuleAttributes() map[string]schema.Attribute {
	attributes := make(map[string]schema.Attribute)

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
