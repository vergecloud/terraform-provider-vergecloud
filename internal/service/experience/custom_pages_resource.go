package provider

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
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &CustomPagesResource{}
	_ resource.ResourceWithImportState = &CustomPagesResource{}
)

// CustomPagesResourceFactory creates a custom pages resource.
func CustomPagesResourceFactory() resource.Resource {
	return &CustomPagesResource{}
}

// CustomPagesResource defines the resource implementation.
type CustomPagesResource struct {
	client *client.Client
}

// CustomPageModel describes a custom page configuration.
type CustomPageModel struct {
	Type       types.String `tfsdk:"type"`
	URL        types.String `tfsdk:"url"`
	StatusCode types.Int64  `tfsdk:"status_code"`
}

// CustomPagesResourceModel describes the resource data model.
type CustomPagesResourceModel struct {
	DomainName        types.String     `tfsdk:"domain_name"`
	ID                types.String     `tfsdk:"id"`
	DdosCaptcha       *CustomPageModel `tfsdk:"ddos_captcha"`
	DdosJS            *CustomPageModel `tfsdk:"ddos_js"`
	Error500          *CustomPageModel `tfsdk:"error_500"`
	FirewallError     *CustomPageModel `tfsdk:"firewall_error"`
	RateLimitExceeded *CustomPageModel `tfsdk:"rate_limit_exceeded"`
	SecureLinkExpired *CustomPageModel `tfsdk:"secure_link_expired"`
	SecureLinkInvalid *CustomPageModel `tfsdk:"secure_link_invalid"`
	UnderConstruction *CustomPageModel `tfsdk:"under_construction"`
	WafProtection     *CustomPageModel `tfsdk:"waf_protection"`
}

// Metadata sets the resource type name.
func (r *CustomPagesResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_custom_pages"
}

// Schema defines the schema for the resource.
func (r *CustomPagesResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	customPageSchema := schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Custom page configuration",
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Type of custom page",
			},
			"url": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "URL of the custom page",
			},
			"status_code": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "HTTP status code to return",
			},
		},
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Custom error pages configuration for a domain.",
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
				MarkdownDescription: "Custom pages identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ddos_captcha":        customPageSchema,
			"ddos_js":             customPageSchema,
			"error_500":           customPageSchema,
			"firewall_error":      customPageSchema,
			"rate_limit_exceeded": customPageSchema,
			"secure_link_expired": customPageSchema,
			"secure_link_invalid": customPageSchema,
			"under_construction":  customPageSchema,
			"waf_protection":      customPageSchema,
		},
	}
}

// Configure configures the resource.
func (r *CustomPagesResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates a new custom pages resource.
func (r *CustomPagesResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data CustomPagesResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildCustomPagesRequest(&data)

	// Create/Update custom pages
	path := r.client.BuildPath("/cdn/v1/custom-pages/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var customPages models.CustomPages
	err := r.client.Put(ctx, path, requestBody, &customPages)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create custom pages, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapCustomPagesToModel(&customPages, &data)

	// Set ID
	data.ID = types.StringValue(data.DomainName.ValueString())

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads the custom pages resource.
func (r *CustomPagesResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data CustomPagesResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get custom pages from API
	path := r.client.BuildPath("/cdn/v1/custom-pages/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var customPages models.CustomPages
	err := r.client.Get(ctx, path, &customPages)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read custom pages, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapCustomPagesToModel(&customPages, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates the custom pages resource.
func (r *CustomPagesResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data CustomPagesResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildCustomPagesRequest(&data)

	// Update custom pages
	path := r.client.BuildPath("/cdn/v1/custom-pages/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var customPages models.CustomPages
	err := r.client.Put(ctx, path, requestBody, &customPages)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update custom pages, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapCustomPagesToModel(&customPages, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes the custom pages resource.
func (r *CustomPagesResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data CustomPagesResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Reset custom pages to default by sending empty configuration
	emptyRequest := map[string]interface{}{}

	path := r.client.BuildPath("/cdn/v1/custom-pages/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var customPages models.CustomPages
	err := r.client.Put(ctx, path, emptyRequest, &customPages)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to reset custom pages, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing custom pages resource.
func (r *CustomPagesResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// Helper methods

// buildCustomPagesRequest builds the request body for custom pages API calls.
func (r *CustomPagesResource) buildCustomPagesRequest(data *CustomPagesResourceModel) map[string]interface{} {
	request := map[string]interface{}{}

	if data.DdosCaptcha != nil {
		request["ddos_captcha"] = r.buildCustomPageRequest(data.DdosCaptcha)
	}

	if data.DdosJS != nil {
		request["ddos_js"] = r.buildCustomPageRequest(data.DdosJS)
	}

	if data.Error500 != nil {
		request["error_500"] = r.buildCustomPageRequest(data.Error500)
	}

	if data.FirewallError != nil {
		request["firewall_error"] = r.buildCustomPageRequest(data.FirewallError)
	}

	if data.RateLimitExceeded != nil {
		request["rate_limit_exceeded"] = r.buildCustomPageRequest(data.RateLimitExceeded)
	}

	if data.SecureLinkExpired != nil {
		request["secure_link_expired"] = r.buildCustomPageRequest(data.SecureLinkExpired)
	}

	if data.SecureLinkInvalid != nil {
		request["secure_link_invalid"] = r.buildCustomPageRequest(data.SecureLinkInvalid)
	}

	if data.UnderConstruction != nil {
		request["under_construction"] = r.buildCustomPageRequest(data.UnderConstruction)
	}

	if data.WafProtection != nil {
		request["waf_protection"] = r.buildCustomPageRequest(data.WafProtection)
	}

	return request
}

// buildCustomPageRequest builds a single custom page request.
func (r *CustomPagesResource) buildCustomPageRequest(page *CustomPageModel) map[string]interface{} {
	request := map[string]interface{}{
		"type": page.Type.ValueString(),
		"url":  page.URL.ValueString(),
	}

	if !page.StatusCode.IsNull() {
		request["status_code"] = page.StatusCode.ValueInt64()
	}

	return request
}

// mapCustomPagesToModel maps custom pages API response to the Terraform model.
func (r *CustomPagesResource) mapCustomPagesToModel(
	customPages *models.CustomPages,
	data *CustomPagesResourceModel,
) {
	if customPages.DdosCaptcha != nil {
		data.DdosCaptcha = r.mapCustomPageToModel(customPages.DdosCaptcha)
	}

	if customPages.DdosJS != nil {
		data.DdosJS = r.mapCustomPageToModel(customPages.DdosJS)
	}

	if customPages.Error500 != nil {
		data.Error500 = r.mapCustomPageToModel(customPages.Error500)
	}

	if customPages.FirewallError != nil {
		data.FirewallError = r.mapCustomPageToModel(customPages.FirewallError)
	}

	if customPages.RateLimitExceeded != nil {
		data.RateLimitExceeded = r.mapCustomPageToModel(customPages.RateLimitExceeded)
	}

	if customPages.SecureLinkExpired != nil {
		data.SecureLinkExpired = r.mapCustomPageToModel(customPages.SecureLinkExpired)
	}

	if customPages.SecureLinkInvalid != nil {
		data.SecureLinkInvalid = r.mapCustomPageToModel(customPages.SecureLinkInvalid)
	}

	if customPages.UnderConstruction != nil {
		data.UnderConstruction = r.mapCustomPageToModel(customPages.UnderConstruction)
	}

	if customPages.WafProtection != nil {
		data.WafProtection = r.mapCustomPageToModel(customPages.WafProtection)
	}
}

// mapCustomPageToModel maps a single custom page to the model.
func (r *CustomPagesResource) mapCustomPageToModel(page *models.CustomPage) *CustomPageModel {
	return &CustomPageModel{
		Type:       types.StringValue(page.Type),
		URL:        types.StringValue(page.URL),
		StatusCode: types.Int64Value(int64(page.StatusCode)),
	}
}
