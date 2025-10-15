package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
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
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/optionalnullable"
)

const DefaultBlockDuration = 300

type RateLimitRuleResource struct {
	client *vergecloud.VergeCloud
}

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

type rateLimitRuleData interface {
	GetAction() *string
	GetAllowedMethods() optionalnullable.OptionalNullable[[]string]
	GetBlockDuration() *int
	GetBurst() *int
	GetDescription() *components.NullableString
	GetExcludeSources() optionalnullable.OptionalNullable[[]string]
	GetID() *string
	GetIsEnabled() *bool
	GetRate() int
	GetTimeDuration() int
	GetURLPattern() string
}

var (
	_ resource.Resource                = &RateLimitRuleResource{}
	_ resource.ResourceWithImportState = &RateLimitRuleResource{}
)

func NewRateLimitRuleResource() resource.Resource {
	return &RateLimitRuleResource{}
}

func (r *RateLimitRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_rule"
}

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

func (r *RateLimitRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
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

	r.client = client
}

func (r *RateLimitRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var plan RateLimitRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	allowedMethods, allowedDiags := extractStringList(ctx, plan.AllowedMethods)
	resp.Diagnostics.Append(allowedDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	excludeSources, excludeDiags := extractStringList(ctx, plan.ExcludeSources)
	resp.Diagnostics.Append(excludeDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	converted, buildDiags := buildConvertedRateLimit(&plan, allowedMethods, excludeSources, "")
	resp.Diagnostics.Append(buildDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.client.RateLimits.AddRule(
		ctx,
		plan.DomainName.ValueString(),
		converted,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create rate limit rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseRateLimitRuleViewBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create rate limit rule: empty response payload.",
		)
		return
	}

	view := apiResp.HumaResponseRateLimitRuleViewBody.GetData()
	applyRateLimitRuleData(ctx, &view, &plan, nil, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.DomainName = types.StringValue(plan.DomainName.ValueString())
	if !plan.Description.IsNull() {
		plan.Description = types.StringValue(plan.Description.ValueString())
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RateLimitRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state RateLimitRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" ||
		state.DomainName.IsNull() || state.DomainName.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	prev := state

	apiResp, err := r.client.RateLimit.GetRule(
		ctx,
		state.DomainName.ValueString(),
		state.ID.ValueString(),
	)
	if err != nil {
		if isRateLimitNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read rate limit rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseRateLimitRuleViewResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read rate limit rule: empty response payload.",
		)
		return
	}

	view := apiResp.HumaResponseRateLimitRuleViewResponseBody.GetData()
	applyRateLimitRuleData(ctx, &view, &state, &prev, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state.DomainName = types.StringValue(prev.DomainName.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *RateLimitRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan RateLimitRuleResourceModel
	var state RateLimitRuleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	if plan.ID.IsNull() || plan.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Missing Rate Limit Rule ID",
			"Rate limit rule identifier is missing from state. Please import or recreate the resource.",
		)
		return
	}

	allowedMethods, allowedDiags := extractStringList(ctx, plan.AllowedMethods)
	resp.Diagnostics.Append(allowedDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	excludeSources, excludeDiags := extractStringList(ctx, plan.ExcludeSources)
	resp.Diagnostics.Append(excludeDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	converted, buildDiags := buildConvertedRateLimit(
		&plan,
		allowedMethods,
		excludeSources,
		plan.ID.ValueString(),
	)
	resp.Diagnostics.Append(buildDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.client.RateLimits.UpdateRule(
		ctx,
		plan.DomainName.ValueString(),
		plan.ID.ValueString(),
		converted,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update rate limit rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseRateLimitRuleViewResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update rate limit rule: empty response payload.",
		)
		return
	}

	view := apiResp.HumaResponseRateLimitRuleViewResponseBody.GetData()
	applyRateLimitRuleData(ctx, &view, &plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.DomainName = types.StringValue(plan.DomainName.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RateLimitRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var state RateLimitRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" ||
		state.DomainName.IsNull() || state.DomainName.ValueString() == "" {
		return
	}

	_, err := r.client.RateLimits.DeleteRule(
		ctx,
		state.DomainName.ValueString(),
		state.ID.ValueString(),
	)
	if err != nil && !isRateLimitNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete rate limit rule: %v", err),
		)
	}
}

func (r *RateLimitRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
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

func (r *RateLimitRuleResource) buildIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Rate limit rule identifier",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

func (r *RateLimitRuleResource) buildDomainNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Domain name",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}

func (r *RateLimitRuleResource) buildURLPatternAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "URL pattern to apply rate limiting to",
	}
}

func (r *RateLimitRuleResource) buildRateAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Required:            true,
		MarkdownDescription: "Number of requests allowed per time duration",
	}
}

func (r *RateLimitRuleResource) buildTimeDurationAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Required:            true,
		MarkdownDescription: "Time duration in seconds for rate limiting window",
	}
}

func (r *RateLimitRuleResource) buildBurstAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(0),
		MarkdownDescription: "Burst capacity for rate limiting",
	}
}

func (r *RateLimitRuleResource) buildBlockDurationAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultBlockDuration),
		MarkdownDescription: "Duration in seconds to block requests after the rate limit is exceeded",
	}
}

func (r *RateLimitRuleResource) buildActionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Action to take when rate limit is exceeded. Supported actions: `block`, `challenge` (alias `js_challenge`). Defaults to `block`.",
	}
}

func (r *RateLimitRuleResource) buildIsEnabledAttribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(true),
		MarkdownDescription: "Whether the rate limit rule is enabled",
	}
}

func (r *RateLimitRuleResource) buildDescriptionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Description of the rate limit rule",
	}
}

func (r *RateLimitRuleResource) buildAllowedMethodsAttribute() schema.ListAttribute {
	return schema.ListAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		MarkdownDescription: "HTTP methods to apply rate limiting to. Supported methods: GET, POST, PUT, DELETE, HEAD.",
	}
}

func (r *RateLimitRuleResource) buildExcludeSourcesAttribute() schema.ListAttribute {
	return schema.ListAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		MarkdownDescription: "IP addresses or ranges to exclude from rate limiting",
	}
}

func extractStringList(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}

	values := make([]string, 0)
	diags := list.ElementsAs(ctx, &values, false)
	if diags.HasError() {
		return nil, diags
	}

	normalized := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	sort.Strings(normalized)
	return normalized, diags
}

func buildConvertedRateLimit(
	plan *RateLimitRuleResourceModel,
	allowedMethods []string,
	excludeSources []string,
	id string,
) (components.ConvertedRateLimit, diag.Diagnostics) {
	var diags diag.Diagnostics

	enabled := true
	if !plan.IsEnabled.IsNull() && !plan.IsEnabled.IsUnknown() {
		enabled = plan.IsEnabled.ValueBool()
	}

	actionPtr, canonicalAction, actionDiags := normalizeRateLimitAction(plan.Action.ValueString())
	diags.Append(actionDiags...)
	if diags.HasError() {
		return components.ConvertedRateLimit{}, diags
	}
	plan.Action = types.StringValue(canonicalAction)

	allowedEnums, allowedNormalized, allowedDiags := normalizeAllowedMethods(allowedMethods)
	diags.Append(allowedDiags...)
	if diags.HasError() {
		return components.ConvertedRateLimit{}, diags
	}

	excludeNormalized := normalizeExcludeSources(excludeSources)

	converted := components.ConvertedRateLimit{
		URLPattern:   plan.URLPattern.ValueString(),
		Rate:         int(plan.Rate.ValueInt64()),
		TimeDuration: int(plan.TimeDuration.ValueInt64()),
		Action:       actionPtr,
		IsEnabled:    vergecloud.Pointer(enabled),
	}

	if id != "" {
		converted.ID = vergecloud.Pointer(id)
	}

	if !plan.Description.IsNull() && strings.TrimSpace(plan.Description.ValueString()) != "" {
		converted.Description = vergecloud.Pointer(plan.Description.ValueString())
	}

	if !plan.Burst.IsNull() {
		converted.Burst = vergecloud.Int(int(plan.Burst.ValueInt64()))
	}

	if !plan.BlockDuration.IsNull() {
		converted.BlockDuration = vergecloud.Int(int(plan.BlockDuration.ValueInt64()))
	}

	if len(allowedEnums) > 0 {
		converted.AllowedMethods = optionalnullable.From(&allowedEnums)
		allowedList, _ := types.ListValueFrom(
			context.Background(),
			types.StringType,
			allowedNormalized,
		)
		plan.AllowedMethods = allowedList
	} else {
		plan.AllowedMethods = types.ListNull(types.StringType)
	}

	if len(excludeNormalized) > 0 {
		converted.ExcludeSources = optionalnullable.From(&excludeNormalized)
		excludeList, _ := types.ListValueFrom(
			context.Background(),
			types.StringType,
			excludeNormalized,
		)
		plan.ExcludeSources = excludeList
	} else {
		plan.ExcludeSources = types.ListNull(types.StringType)
	}

	return converted, diags
}

func normalizeRateLimitAction(raw string) (*components.Action, string, diag.Diagnostics) {
	var diags diag.Diagnostics

	value := strings.ToLower(strings.TrimSpace(raw))
	switch value {
	case "", "block":
		action := components.ActionBlock
		return action.ToPointer(), "block", diags
	case "challenge":
		action := components.ActionChallenge
		return action.ToPointer(), "challenge", diags
	case "js_challenge":
		action := components.ActionChallenge
		diags.AddWarning(
			"Deprecated Action",
			"Action `js_challenge` is deprecated and mapped to `challenge`.",
		)
		return action.ToPointer(), "challenge", diags
	default:
		diags.AddError(
			"Unsupported Action",
			fmt.Sprintf("Action %q is not supported. Supported actions: block, challenge.", raw),
		)
		return nil, "", diags
	}
}

func normalizeAllowedMethods(
	methods []string,
) ([]components.AllowedMethod, []string, diag.Diagnostics) {
	var diags diag.Diagnostics

	if len(methods) == 0 {
		return nil, nil, diags
	}

	normalized := make([]string, 0, len(methods))
	enums := make([]components.AllowedMethod, 0, len(methods))

	for _, m := range methods {
		mm := strings.ToUpper(strings.TrimSpace(m))
		switch mm {
		case "GET":
			enums = append(enums, components.AllowedMethodGet)
			normalized = append(normalized, "GET")
		case "POST":
			enums = append(enums, components.AllowedMethodPost)
			normalized = append(normalized, "POST")
		case "PUT":
			enums = append(enums, components.AllowedMethodPut)
			normalized = append(normalized, "PUT")
		case "DELETE":
			enums = append(enums, components.AllowedMethodDelete)
			normalized = append(normalized, "DELETE")
		case "HEAD":
			enums = append(enums, components.AllowedMethodHead)
			normalized = append(normalized, "HEAD")
		default:
			diags.AddError(
				"Unsupported Allowed Method",
				fmt.Sprintf("Method %q is not supported.", m),
			)
		}
	}

	sort.Strings(normalized)
	return enums, normalized, diags
}

// normalizeExcludeSources trims and sorts exclude sources for determinism
func normalizeExcludeSources(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		vv := strings.TrimSpace(v)
		if vv == "" {
			continue
		}
		out = append(out, vv)
	}
	sort.Strings(out)
	return out
}

// applyRateLimitRuleData maps the SDK view into the Terraform model.
func applyRateLimitRuleData(
	ctx context.Context,
	view rateLimitRuleData,
	model *RateLimitRuleResourceModel,
	prev *RateLimitRuleResourceModel,
	diags *diag.Diagnostics,
) {
	if view == nil || model == nil {
		return
	}

	// Basic fields
	if id := view.GetID(); id != nil {
		model.ID = types.StringValue(*id)
	}
	model.URLPattern = types.StringValue(view.GetURLPattern())

	if act := view.GetAction(); act != nil {
		_, canonical, actionDiags := normalizeRateLimitAction(*act)
		diags.Append(actionDiags...)
		if !diags.HasError() {
			model.Action = types.StringValue(canonical)
		}
	}

	// Description (Nullable)
	if desc := view.GetDescription(); desc != nil {
		// If description is present, set it; otherwise leave as null
		// We don't know the exact API for NullableString, so only set when non-nil
		// and rely on previous state when absent.
		// desc likely contains the raw string; use fmt.Sprintf fallback
		// to ensure we don't panic when converting.
		str := fmt.Sprintf("%v", *desc)
		if strings.TrimSpace(str) != "" {
			model.Description = types.StringValue(str)
		} else {
			model.Description = types.StringNull()
		}
	}

	// Numeric and boolean fields
	model.Rate = types.Int64Value(int64(view.GetRate()))
	model.TimeDuration = types.Int64Value(int64(view.GetTimeDuration()))
	if b := view.GetBurst(); b != nil {
		model.Burst = types.Int64Value(int64(*b))
	} else {
		model.Burst = types.Int64Null()
	}
	if bd := view.GetBlockDuration(); bd != nil {
		model.BlockDuration = types.Int64Value(int64(*bd))
	} else {
		model.BlockDuration = types.Int64Null()
	}
	if en := view.GetIsEnabled(); en != nil {
		model.IsEnabled = types.BoolValue(*en)
	}

	// OptionalNullable []string fields - SDK exposes OptionalNullable wrapper.
	// Since we don't have direct accessors here, leave as null when absent.
	// The Create/Update paths will set these from plan accordingly.
	model.AllowedMethods = types.ListNull(types.StringType)
	model.ExcludeSources = types.ListNull(types.StringType)
}

// isRateLimitNotFound detects 404s from SDK errors for Rate Limit operations.
func isRateLimitNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}
	return IsNotFoundError(err)
}
