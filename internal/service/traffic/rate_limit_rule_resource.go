// Package traffic implements VergeCloud rate limiting, DDoS, and active health check Terraform types.
package traffic

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &rateLimitRuleResource{}
	_ resource.ResourceWithImportState = &rateLimitRuleResource{}
)

// RateLimitRuleResource manages a domain rate limiting rule.
func RateLimitRuleResource() resource.Resource {
	return &rateLimitRuleResource{}
}

type rateLimitRuleResource struct {
	client *client.Client
}

type rateLimitRuleModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	Action         types.String `tfsdk:"action"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	URLPattern     types.String `tfsdk:"url_pattern"`
	Description    types.String `tfsdk:"description"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
	Rate           types.Int64  `tfsdk:"rate"`
	Burst          types.Int64  `tfsdk:"burst"`
	BlockDuration  types.Int64  `tfsdk:"block_duration"`
	TimeDuration   types.Int64  `tfsdk:"time_duration"`
	AllowedMethods types.List   `tfsdk:"allowed_methods"`
	ActionDetails  types.String `tfsdk:"action_details"`
}

func (r *rateLimitRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_rule"
}

func (r *rateLimitRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Rate limiting rule for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Rate limiting rule identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the rule belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"action": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Action to take (block, challenge, js_challenge, ...).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled.",
			},
			"url_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "URL pattern the rule matches.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Free-form description.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"exclude_sources": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Sources excluded from the rule.",
			},
			"rate": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Number of requests allowed per time duration.",
			},
			"burst": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Burst size.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"block_duration": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Block duration in seconds.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"time_duration": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Time window in seconds.",
			},
			"allowed_methods": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "HTTP methods allowed by the rule.",
			},
			"action_details": tfhelper.JSONAttribute(
				"Action details object, see the VergeCloud API reference.",
			),
		},
	}
}

func (r *rateLimitRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *rateLimitRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data rateLimitRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandRateLimitRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingRulesStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		RateLimitRule(rule).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create rate limiting rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenRateLimitRule(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data rateLimitRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingRulesShow(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read rate limiting rule: %s", sdkErr),
		)
		return
	}

	rule := result.GetData()
	flattenRateLimitRule(&rule, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data rateLimitRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandRateLimitRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	update := cdn.RateLimitRuleUpdate{
		Action:         rule.Action,
		IsEnabled:      rule.IsEnabled,
		UrlPattern:     tfhelper.StringPtr(data.URLPattern),
		Description:    rule.Description,
		ExcludeSources: rule.ExcludeSources,
		Rate:           tfhelper.Int32Ptr(data.Rate),
		Burst:          rule.Burst,
		BlockDuration:  rule.BlockDuration,
		TimeDuration:   tfhelper.Int32Ptr(data.TimeDuration),
		AllowedMethods: rule.AllowedMethods,
		ActionDetails:  rule.ActionDetails,
	}

	result, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingRulesUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		RateLimitRuleUpdate(update).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update rate limiting rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenRateLimitRule(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data rateLimitRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingRulesDestroy(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete rate limiting rule: %s", sdkErr),
		)
	}
}

func (r *rateLimitRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func expandRateLimitRule(data rateLimitRuleModel) (cdn.RateLimitRule, error) {
	rule := cdn.RateLimitRule{
		Action:         tfhelper.StringPtr(data.Action),
		IsEnabled:      tfhelper.BoolPtr(data.IsEnabled),
		UrlPattern:     data.URLPattern.ValueString(),
		Description:    tfhelper.NullableString(data.Description),
		ExcludeSources: expandStringList(data.ExcludeSources),
		Rate:           tfhelper.Int32(data.Rate),
		Burst:          tfhelper.Int32Ptr(data.Burst),
		BlockDuration:  tfhelper.Int32Ptr(data.BlockDuration),
		TimeDuration:   tfhelper.Int32(data.TimeDuration),
		AllowedMethods: expandStringList(data.AllowedMethods),
	}

	if !data.ActionDetails.IsNull() && !data.ActionDetails.IsUnknown() {
		var details cdn.ChallengeAction
		if err := tfhelper.UnmarshalJSON(data.ActionDetails, &details); err != nil {
			return rule, err
		}

		rule.ActionDetails = &details
	}

	return rule, nil
}

func flattenRateLimitRule(rule *cdn.RateLimitRuleView, data *rateLimitRuleModel) {
	if rule == nil {
		return
	}

	data.ID = tfhelper.StringValue(rule.Id)
	data.Action = tfhelper.StringValue(rule.Action)
	data.IsEnabled = tfhelper.BoolValue(rule.IsEnabled)
	data.URLPattern = tfhelper.StringValue(rule.UrlPattern)
	data.Description = tfhelper.NullableStringValue(rule.Description)
	data.ExcludeSources = flattenStringList(rule.ExcludeSources)
	data.Rate = tfhelper.Int32Value(rule.Rate)
	data.Burst = tfhelper.Int32Value(rule.Burst)
	data.BlockDuration = tfhelper.Int32Value(rule.BlockDuration)
	data.TimeDuration = tfhelper.Int32Value(rule.TimeDuration)
	data.AllowedMethods = flattenStringList(rule.AllowedMethods)
	data.ActionDetails = tfhelper.JSONStringOrNull(rule.ActionDetails)
}

// expandStringList converts a Terraform list of strings into a Go slice.
func expandStringList(list types.List) []string {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}

	elements := list.Elements()
	values := make([]string, 0, len(elements))

	for _, element := range elements {
		value, ok := element.(types.String)
		if !ok {
			continue
		}

		values = append(values, value.ValueString())
	}

	return values
}

// flattenStringList converts a Go slice of strings into a Terraform list.
func flattenStringList(values []string) types.List {
	if values == nil {
		return types.ListNull(types.StringType)
	}

	elements := make([]attr.Value, len(values))
	for i, value := range values {
		elements[i] = types.StringValue(value)
	}

	return types.ListValueMust(types.StringType, elements)
}
