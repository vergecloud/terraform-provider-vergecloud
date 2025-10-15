package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
)

var (
	_ resource.Resource                = &WAFRuleResource{}
	_ resource.ResourceWithImportState = &WAFRuleResource{}
)

func NewWAFRuleResource() resource.Resource {
	return &WAFRuleResource{}
}

type WAFRuleResource struct {
	client *vergecloud.VergeCloud
}

type WAFRuleResourceModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	RuleID     types.String `tfsdk:"rule_id"`
	Action     types.String `tfsdk:"action"`
	IsEnabled  types.Bool   `tfsdk:"is_enabled"`
}

func (r *WAFRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_rule"
}

func (r *WAFRuleResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a VergeCloud WAF rule.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique identifier of the WAF rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain associated with the WAF rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rule_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Identifier of the WAF rule to manage.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"action": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Action taken when the rule matches (allow, block, challenge, js_challenge, managed_challenge, log).",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled.",
			},
		},
	}
}

func (r *WAFRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *WAFRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data WAFRuleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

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

	domain := data.DomainName.ValueString()
	ruleID := data.RuleID.ValueString()

	payload := components.WafRule{}
	if ruleID != "" {
		payload.ID = vergecloud.Pointer(ruleID)
	}

	if actionPtr := stringPointerFromValue(data.Action); actionPtr != nil {
		payload.Action = actionPtr
	}

	if enabledPtr := boolPointerFromValue(data.IsEnabled); enabledPtr != nil {
		payload.IsEnabled = enabledPtr
	}

	apiResp, err := r.client.Waf.CreateRule(
		ctx,
		domain,
		payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create WAF rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseWafRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create WAF rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseWafRuleBody.Data

	r.applyAPIRule(&data, rule)
	data.DomainName = types.StringValue(domain)
	if data.RuleID.IsNull() || data.RuleID.ValueString() == "" {
		data.RuleID = types.StringValue(ruleID)
	}
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		data.ID = types.StringValue(ruleID)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data WAFRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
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

	domain := data.DomainName.ValueString()
	identifier := data.ID.ValueString()
	if identifier == "" {
		identifier = data.RuleID.ValueString()
	}

	apiResp, err := r.client.Waf.GetRule(
		ctx,
		domain,
		identifier,
	)
	if err != nil {
		if isRuleNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseWafRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read WAF rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseWafRuleBody.Data
	r.applyAPIRule(&data, rule)

	if data.RuleID.IsNull() || data.RuleID.ValueString() == "" {
		if id := rule.GetID(); id != nil {
			data.RuleID = types.StringValue(*id)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data WAFRuleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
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

	domain := data.DomainName.ValueString()
	identifier := data.ID.ValueString()
	if identifier == "" {
		identifier = data.RuleID.ValueString()
	}

	payload := components.WafRule{}
	if actionPtr := stringPointerFromValue(data.Action); actionPtr != nil {
		payload.Action = actionPtr
	}
	if enabledPtr := boolPointerFromValue(data.IsEnabled); enabledPtr != nil {
		payload.IsEnabled = enabledPtr
	}

	apiResp, err := r.client.Waf.UpdateRule(
		ctx,
		domain,
		identifier,
		payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseWafRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update WAF rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseWafRuleBody.Data
	r.applyAPIRule(&data, rule)
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		data.ID = types.StringValue(identifier)
	}
	if data.RuleID.IsNull() || data.RuleID.ValueString() == "" {
		data.RuleID = types.StringValue(identifier)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data WAFRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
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

	domain := data.DomainName.ValueString()
	identifier := data.ID.ValueString()
	if identifier == "" {
		identifier = data.RuleID.ValueString()
	}

	_, err := r.client.Waf.DeleteRule(
		ctx,
		domain,
		identifier,
	)
	if err != nil && !isRuleNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete WAF rule: %v", err),
		)
	}
}

func (r *WAFRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:waf_rule_id",
		)
		return
	}

	domain := parts[0]
	rule := parts[1]

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), domain)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), rule)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rule_id"), rule)...)
}

func (r *WAFRuleResource) applyAPIRule(model *WAFRuleResourceModel, apiRule components.WafRule) {
	if id := apiRule.GetID(); id != nil {
		model.ID = types.StringValue(*id)
		model.RuleID = types.StringValue(*id)
	}

	model.Action = stringValueFromPointer(apiRule.GetAction())
	model.IsEnabled = boolValueFromPointer(apiRule.GetIsEnabled())
}

func stringPointerFromValue(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	str := value.ValueString()
	if str == "" {
		return nil
	}

	return vergecloud.Pointer(str)
}

func boolPointerFromValue(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	val := value.ValueBool()
	return vergecloud.Pointer(val)
}

func stringValueFromPointer(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}

	return types.StringValue(*value)
}

func boolValueFromPointer(value *bool) types.Bool {
	if value == nil {
		return types.BoolNull()
	}

	return types.BoolValue(*value)
}

func isRuleNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
