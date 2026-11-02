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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Rate limit configuration constants.
const (
	// DefaultBlockDuration is the default block duration for rate limit rules.
	DefaultBlockDuration = 300
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &RateLimitRuleResource{}
	_ resource.ResourceWithImportState = &RateLimitRuleResource{}
)

// RateLimitRuleResourceFactory creates a rate limit rule resource.
func RateLimitRuleResourceFactory() resource.Resource {
	return &RateLimitRuleResource{}
}

// RateLimitRuleResource defines the resource implementation.
type RateLimitRuleResource struct {
	client *client.Client
}

// RateLimitRuleResourceModel describes the resource data model.
type RateLimitRuleResourceModel struct {
	AllowedMethods types.List   `tfsdk:"allowed_methods"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	URLPattern     types.String `tfsdk:"url_pattern"`
	Action         types.String `tfsdk:"action"`
	Description    types.String `tfsdk:"description"`
	Rate           types.Int64  `tfsdk:"rate"`
	TimeDuration   types.Int64  `tfsdk:"time_duration"`
	Burst          types.Int64  `tfsdk:"burst"`
	BlockDuration  types.Int64  `tfsdk:"block_duration"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
}

// Metadata returns the metadata for the rate limit rule resource.
func (r *RateLimitRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_rule"
}

// Schema defines the schema for the rate limit rule resource.
func (r *RateLimitRuleResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Rate limit rule resource for VergeCloud CDN",
		Attributes:          r.buildSchemaAttributes(),
	}
}

// Create creates a rate limit rule in the API.
func (r *RateLimitRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data RateLimitRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert allowed methods and exclude sources
	var allowedMethods []string
	if !data.AllowedMethods.IsNull() {
		resp.Diagnostics.Append(data.AllowedMethods.ElementsAs(ctx, &allowedMethods, false)...)

		if resp.Diagnostics.HasError() {
			return
		}
	}

	var excludeSources []string
	if !data.ExcludeSources.IsNull() {
		resp.Diagnostics.Append(data.ExcludeSources.ElementsAs(ctx, &excludeSources, false)...)

		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Create API request
	createReq := models.CreateRateLimitRuleRequest{
		URLPattern:     data.URLPattern.ValueString(),
		Rate:           int(data.Rate.ValueInt64()),
		TimeDuration:   int(data.TimeDuration.ValueInt64()),
		Burst:          int(data.Burst.ValueInt64()),
		BlockDuration:  int(data.BlockDuration.ValueInt64()),
		Action:         data.Action.ValueString(),
		IsEnabled:      data.IsEnabled.ValueBool(),
		Description:    data.Description.ValueString(),
		AllowedMethods: allowedMethods,
		ExcludeSources: excludeSources,
	}

	// Call API
	var rateLimitRule models.RateLimitRule

	path := r.client.BuildPath(
		"/cdn/v1/rate-limit/{domain}/rules", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &rateLimitRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create rate limit rule, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapRateLimitRuleToModel(ctx, &rateLimitRule, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a rate limit rule from the API.
func (r *RateLimitRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data          RateLimitRuleResourceModel
		rateLimitRule models.RateLimitRule
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/rate-limit/{domain}/rules/{id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*RateLimitRuleResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain": d.DomainName.ValueString(),
				"id":     d.ID.ValueString(),
			}
		},
		ResourceName: "rate limit rule",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			rateLimitRule, ok := apiResponse.(*models.RateLimitRule)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to RateLimitRule model",
				)
				return
			}
			model, ok := data.(*RateLimitRuleResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to RateLimitRuleResourceModel",
				)
				return
			}
			r.mapRateLimitRuleToModel(ctx, rateLimitRule, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &rateLimitRule)
}

// Update updates a rate limit rule in the API.
func (r *RateLimitRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data RateLimitRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert allowed methods and exclude sources
	var allowedMethods []string
	if !data.AllowedMethods.IsNull() {
		resp.Diagnostics.Append(data.AllowedMethods.ElementsAs(ctx, &allowedMethods, false)...)

		if resp.Diagnostics.HasError() {
			return
		}
	}

	var excludeSources []string
	if !data.ExcludeSources.IsNull() {
		resp.Diagnostics.Append(data.ExcludeSources.ElementsAs(ctx, &excludeSources, false)...)

		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Create API request
	isEnabled := data.IsEnabled.ValueBool()
	updateReq := models.UpdateRateLimitRuleRequest{
		URLPattern:     data.URLPattern.ValueString(),
		Rate:           int(data.Rate.ValueInt64()),
		TimeDuration:   int(data.TimeDuration.ValueInt64()),
		Burst:          int(data.Burst.ValueInt64()),
		BlockDuration:  int(data.BlockDuration.ValueInt64()),
		Action:         data.Action.ValueString(),
		IsEnabled:      &isEnabled,
		Description:    data.Description.ValueString(),
		AllowedMethods: allowedMethods,
		ExcludeSources: excludeSources,
	}

	// Call API
	var rateLimitRule models.RateLimitRule

	path := r.client.BuildPath(
		"/cdn/v1/rate-limit/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &rateLimitRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update rate limit rule, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapRateLimitRuleToModel(ctx, &rateLimitRule, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a rate limit rule from the API.
func (r *RateLimitRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data RateLimitRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete rate limit rule via API
	path := r.client.BuildPath(
		"/cdn/v1/rate-limit/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete rate limit rule, got error: %s", err),
		)

		return
	}
}

// ImportState imports a rate limit rule from the API.
func (r *RateLimitRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:rate_limit_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:rate_limit_rule_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// Configure configures the rate limit rule resource.
func (r *RateLimitRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// buildSchemaAttributes creates the schema attributes for the rate limit rule resource.
func (r *RateLimitRuleResource) buildSchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":              r.buildIDAttribute(),
		"domain_name":     r.buildDomainNameAttribute(),
		"url_pattern":     r.buildURLPatternAttribute(),
		"rate":            r.buildRateAttribute(),
		"time_duration":   r.buildTimeDurationAttribute(),
		"burst":           r.buildBurstAttribute(),
		"block_duration":  r.buildBlockDurationAttribute(),
		"action":          r.buildActionAttribute(),
		"is_enabled":      r.buildIsEnabledAttribute(),
		"description":     r.buildDescriptionAttribute(),
		"allowed_methods": r.buildAllowedMethodsAttribute(),
		"exclude_sources": r.buildExcludeSourcesAttribute(),
	}
}

// buildIDAttribute creates the ID attribute schema.
func (r *RateLimitRuleResource) buildIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Rate limit rule identifier",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// buildDomainNameAttribute creates the domain name attribute schema.
func (r *RateLimitRuleResource) buildDomainNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Domain name",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}

// buildURLPatternAttribute creates the URL pattern attribute schema.
func (r *RateLimitRuleResource) buildURLPatternAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "URL pattern to apply rate limiting to",
	}
}

// buildRateAttribute creates the rate attribute schema.
func (r *RateLimitRuleResource) buildRateAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Required:            true,
		MarkdownDescription: "Number of requests allowed per time duration",
	}
}

// buildTimeDurationAttribute creates the time duration attribute schema.
func (r *RateLimitRuleResource) buildTimeDurationAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Required:            true,
		MarkdownDescription: "Time duration in seconds for rate limiting window",
	}
}

// buildBurstAttribute creates the burst attribute schema.
func (r *RateLimitRuleResource) buildBurstAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(0),
		MarkdownDescription: "Burst capacity for rate limiting",
	}
}

// buildBlockDurationAttribute creates the block duration attribute schema.
func (r *RateLimitRuleResource) buildBlockDurationAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultBlockDuration),
		MarkdownDescription: "Duration in seconds to block requests after rate limit is exceeded",
	}
}

// buildActionAttribute creates the action attribute schema.
func (r *RateLimitRuleResource) buildActionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Action to take when rate limit is exceeded (block, challenge, js_challenge)",
	}
}

// buildIsEnabledAttribute creates the is_enabled attribute schema.
func (r *RateLimitRuleResource) buildIsEnabledAttribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(true),
		MarkdownDescription: "Whether the rate limit rule is enabled",
	}
}

// buildDescriptionAttribute creates the description attribute schema.
func (r *RateLimitRuleResource) buildDescriptionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Description of the rate limit rule",
	}
}

// buildAllowedMethodsAttribute creates the allowed methods attribute schema.
func (r *RateLimitRuleResource) buildAllowedMethodsAttribute() schema.ListAttribute {
	return schema.ListAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		MarkdownDescription: "HTTP methods to apply rate limiting to",
	}
}

// buildExcludeSourcesAttribute creates the exclude sources attribute schema.
func (r *RateLimitRuleResource) buildExcludeSourcesAttribute() schema.ListAttribute {
	return schema.ListAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		MarkdownDescription: "IP addresses or ranges to exclude from rate limiting",
	}
}

// mapRateLimitRuleToModel maps a RateLimitRule API response to the Terraform model.
func (r *RateLimitRuleResource) mapRateLimitRuleToModel(
	ctx context.Context,
	rlr *models.RateLimitRule,
	data *RateLimitRuleResourceModel,
	diags *diag.Diagnostics,
) {
	data.ID = types.StringValue(rlr.ID)
	data.URLPattern = types.StringValue(rlr.URLPattern)
	data.Rate = types.Int64Value(int64(rlr.Rate))
	data.TimeDuration = types.Int64Value(int64(rlr.TimeDuration))
	data.Burst = types.Int64Value(int64(rlr.Burst))
	data.BlockDuration = types.Int64Value(int64(rlr.BlockDuration))
	data.Action = types.StringValue(rlr.Action)
	data.IsEnabled = types.BoolValue(rlr.IsEnabled)
	data.Description = types.StringValue(rlr.Description)

	// Convert allowed methods
	if len(rlr.AllowedMethods) > 0 {
		allowedMethodsList, diagsConvert := types.ListValueFrom(
			ctx,
			types.StringType,
			rlr.AllowedMethods,
		)
		diags.Append(diagsConvert...)

		if !diags.HasError() {
			data.AllowedMethods = allowedMethodsList
		}
	}

	// Convert exclude sources
	if len(rlr.ExcludeSources) > 0 {
		excludeSourcesList, diagsConvert := types.ListValueFrom(
			ctx,
			types.StringType,
			rlr.ExcludeSources,
		)
		diags.Append(diagsConvert...)

		if !diags.HasError() {
			data.ExcludeSources = excludeSourcesList
		}
	}
}
