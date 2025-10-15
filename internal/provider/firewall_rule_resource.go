package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
)

var (
	_ resource.Resource                = &FirewallRuleResource{}
	_ resource.ResourceWithImportState = &FirewallRuleResource{}
)

func NewFirewallRuleResource() resource.Resource {
	return &FirewallRuleResource{}
}

type FirewallRuleResource struct {
	client *vergecloud.VergeCloud
}

type FirewallRuleResourceModel struct {
	ActionDetails types.Map    `tfsdk:"action_details"`
	ID            types.String `tfsdk:"id"`
	DomainName    types.String `tfsdk:"domain_name"`
	Name          types.String `tfsdk:"name"`
	FilterExpr    types.String `tfsdk:"filter_expr"`
	Action        types.String `tfsdk:"action"`
	Note          types.String `tfsdk:"note"`
	Priority      types.Int64  `tfsdk:"priority"`
	IsEnabled     types.Bool   `tfsdk:"is_enabled"`
}

func (r *FirewallRuleResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (r *FirewallRuleResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a VergeCloud firewall rule.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Firewall rule identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name the rule belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Human-readable name for the rule.",
			},
			"filter_expr": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Firewall filter expression.",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action to take when the rule matches. Supported values: `allow`, `deny`, `bypass`, `challenge`, plus legacy aliases `block`, `js_challenge`, `managed_challenge` (mapped to the underlying challenge modes).",
			},
			"action_details": schema.MapAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Additional settings for `bypass` or `challenge` actions. Accepted keys: `challenge`, `rlimit`, `waf` (for bypass); `mode`, `ttl`, `https_only` (for challenge). Values are interpreted as booleans or integers as appropriate.",
			},
			"is_enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether the rule is active.",
			},
			"priority": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Read-only priority assigned by VergeCloud (lower numbers execute earlier).",
			},
			"note": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional note describing the rule.",
			},
		},
	}
}

func (r *FirewallRuleResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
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

func (r *FirewallRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data FirewallRuleResourceModel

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

	actionCtx, actionDiags := resolveFirewallAction(data.Action)
	resp.Diagnostics.Append(actionDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, payloadDiags := buildCreateFirewallRulePayload(ctx, &data, actionCtx)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	apiResp, err := r.client.Firewall.CreateRule(
		ctx,
		domain,
		*payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create firewall rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedFirewallBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create firewall rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseConvertedFirewallBody.Data
	r.applyAPIFirewallRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	data.DomainName = types.StringValue(domain)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data FirewallRuleResourceModel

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
	id := data.ID.ValueString()

	apiResp, err := r.client.Firewalls.Get(
		ctx,
		domain,
		id,
	)
	if err != nil {
		if isFirewallRuleNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedFirewallBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read firewall rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseConvertedFirewallBody.Data
	r.applyAPIFirewallRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data FirewallRuleResourceModel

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

	actionCtx, actionDiags := resolveFirewallAction(data.Action)
	resp.Diagnostics.Append(actionDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, payloadDiags := buildUpdateFirewallRulePayload(ctx, &data, actionCtx)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	apiResp, err := r.client.Firewall.Update(
		ctx,
		domain,
		id,
		*payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update firewall rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedFirewallBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update firewall rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseConvertedFirewallBody.Data
	r.applyAPIFirewallRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data FirewallRuleResourceModel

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

	_, err := r.client.Firewall.DeleteRule(
		ctx,
		data.DomainName.ValueString(),
		data.ID.ValueString(),
	)
	if err != nil && !isFirewallRuleNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete firewall rule: %v", err),
		)
	}
}

func (r *FirewallRuleResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:firewall_rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// Helpers --------------------------------------------------------------------

type firewallActionContext struct {
	canonical            string
	createAction         operations.StoreFirewallAction
	updateAction         operations.UpdateFirewallAction
	defaultChallengeMode *int64
}

func resolveFirewallAction(value types.String) (firewallActionContext, diag.Diagnostics) {
	var diags diag.Diagnostics

	if value.IsNull() || value.IsUnknown() {
		diags.AddError("Missing Action", "Firewall rule action must be provided.")
		return firewallActionContext{}, diags
	}

	lower := strings.ToLower(value.ValueString())

	switch lower {
	case "allow":
		return firewallActionContext{
			canonical:    "allow",
			createAction: operations.StoreFirewallActionAllow,
			updateAction: operations.UpdateFirewallActionAllow,
		}, diags
	case "deny", "block":
		return firewallActionContext{
			canonical:    "deny",
			createAction: operations.StoreFirewallActionDeny,
			updateAction: operations.UpdateFirewallActionDeny,
		}, diags
	case "bypass":
		return firewallActionContext{
			canonical:    "bypass",
			createAction: operations.StoreFirewallActionBypass,
			updateAction: operations.UpdateFirewallActionBypass,
		}, diags
	case "challenge":
		return firewallActionContext{
			canonical:    "challenge",
			createAction: operations.StoreFirewallActionChallenge,
			updateAction: operations.UpdateFirewallActionChallenge,
		}, diags
	case "js_challenge":
		mode := int64(2)
		return firewallActionContext{
			canonical:            "challenge",
			createAction:         operations.StoreFirewallActionChallenge,
			updateAction:         operations.UpdateFirewallActionChallenge,
			defaultChallengeMode: &mode,
		}, diags
	case "managed_challenge":
		mode := int64(3)
		return firewallActionContext{
			canonical:            "challenge",
			createAction:         operations.StoreFirewallActionChallenge,
			updateAction:         operations.UpdateFirewallActionChallenge,
			defaultChallengeMode: &mode,
		}, diags
	default:
		diags.AddError(
			"Unsupported Action",
			fmt.Sprintf(
				"Firewall rule action %q is not supported. Valid values: allow, deny, bypass, challenge, block, js_challenge, managed_challenge.",
				value.ValueString(),
			),
		)
		return firewallActionContext{}, diags
	}
}

func buildCreateFirewallRulePayload(
	ctx context.Context,
	data *FirewallRuleResourceModel,
	actionCtx firewallActionContext,
) (*operations.StoreFirewallBaseFirewallRule, diag.Diagnostics) {
	var diags diag.Diagnostics

	payload := operations.StoreFirewallBaseFirewallRule{
		Name:       data.Name.ValueString(),
		FilterExpr: data.FilterExpr.ValueString(),
		Action:     actionCtx.createAction,
		IsEnabled:  vergecloud.Pointer(data.IsEnabled.ValueBool()),
	}

	if !data.Note.IsNull() && !data.Note.IsUnknown() {
		note := data.Note.ValueString()
		payload.Note = &note
	}

	details, detailsDiags := buildCreateActionDetails(ctx, data.ActionDetails, actionCtx)
	diags.Append(detailsDiags...)
	if diags.HasError() {
		return nil, diags
	}

	if details != nil {
		payload.ActionDetails = details
	}

	// Ensure canonical action is stored back in the model for consistency.
	data.Action = types.StringValue(actionCtx.canonical)

	return &payload, diags
}

func buildUpdateFirewallRulePayload(
	ctx context.Context,
	data *FirewallRuleResourceModel,
	actionCtx firewallActionContext,
) (*operations.UpdateFirewallBaseFirewallRule, diag.Diagnostics) {
	var diags diag.Diagnostics

	payload := operations.UpdateFirewallBaseFirewallRule{
		Name:       data.Name.ValueString(),
		FilterExpr: data.FilterExpr.ValueString(),
		Action:     actionCtx.updateAction,
		IsEnabled:  vergecloud.Pointer(data.IsEnabled.ValueBool()),
	}

	if !data.Note.IsNull() && !data.Note.IsUnknown() {
		note := data.Note.ValueString()
		payload.Note = &note
	}

	details, detailsDiags := buildUpdateActionDetails(ctx, data.ActionDetails, actionCtx)
	diags.Append(detailsDiags...)
	if diags.HasError() {
		return nil, diags
	}

	if details != nil {
		payload.ActionDetails = details
	}

	data.Action = types.StringValue(actionCtx.canonical)

	return &payload, diags
}

func buildCreateActionDetails(
	ctx context.Context,
	value types.Map,
	actionCtx firewallActionContext,
) (*operations.StoreFirewallFirewallActionDetails, diag.Diagnostics) {
	params, diags := lfExtractStringMap(ctx, value)
	if diags.HasError() {
		return nil, diags
	}

	switch actionCtx.canonical {
	case "bypass":
		if len(params) == 0 {
			return nil, diags
		}
		bypass, bypassDiags := parseBypassActionDetails(params)
		diags.Append(bypassDiags...)
		if diags.HasError() {
			return nil, diags
		}
		details := operations.CreateStoreFirewallFirewallActionDetailsStoreFirewallBypassAction(*bypass)
		return &details, diags

	case "challenge":
		// Apply default mode for legacy js/managed challenge if user did not supply one.
		if _, ok := params["mode"]; !ok && actionCtx.defaultChallengeMode != nil {
			params["mode"] = strconv.FormatInt(*actionCtx.defaultChallengeMode, 10)
		}

		if len(params) == 0 {
			if actionCtx.defaultChallengeMode == nil {
				return nil, diags
			}
		}

		challenge, challengeDiags := parseChallengeActionDetails(params)
		diags.Append(challengeDiags...)
		if diags.HasError() {
			return nil, diags
		}

		if challenge == nil {
			return nil, diags
		}

		details := operations.CreateStoreFirewallFirewallActionDetailsStoreFirewallChallengeAction(*challenge)
		return &details, diags

	default:
		if len(params) > 0 {
			diags.AddError(
				"Unexpected action_details",
				fmt.Sprintf(
					"Action details are only supported for bypass or challenge actions. Received values for action %q.",
					actionCtx.canonical,
				),
			)
		}
		return nil, diags
	}
}

func buildUpdateActionDetails(
	ctx context.Context,
	value types.Map,
	actionCtx firewallActionContext,
) (*operations.UpdateFirewallFirewallActionDetails, diag.Diagnostics) {
	params, diags := lfExtractStringMap(ctx, value)
	if diags.HasError() {
		return nil, diags
	}

	switch actionCtx.canonical {
	case "bypass":
		if len(params) == 0 {
			return nil, diags
		}
		bypass, bypassDiags := parseUpdateBypassActionDetails(params)
		diags.Append(bypassDiags...)
		if diags.HasError() {
			return nil, diags
		}
		details := operations.CreateUpdateFirewallFirewallActionDetailsUpdateFirewallBypassAction(*bypass)
		return &details, diags

	case "challenge":
		if _, ok := params["mode"]; !ok && actionCtx.defaultChallengeMode != nil {
			params["mode"] = strconv.FormatInt(*actionCtx.defaultChallengeMode, 10)
		}

		if len(params) == 0 {
			if actionCtx.defaultChallengeMode == nil {
				return nil, diags
			}
		}

		challenge, challengeDiags := parseUpdateChallengeActionDetails(params)
		diags.Append(challengeDiags...)
		if diags.HasError() {
			return nil, diags
		}

		if challenge == nil {
			return nil, diags
		}

		details := operations.CreateUpdateFirewallFirewallActionDetailsUpdateFirewallChallengeAction(*challenge)
		return &details, diags

	default:
		if len(params) > 0 {
			diags.AddError(
				"Unexpected action_details",
				fmt.Sprintf(
					"Action details are only supported for bypass or challenge actions. Received values for action %q.",
					actionCtx.canonical,
				),
			)
		}
		return nil, diags
	}
}

func (r *FirewallRuleResource) applyAPIFirewallRule(
	ctx context.Context,
	apiRule *components.ConvertedFirewall,
	data *FirewallRuleResourceModel,
	diags *diag.Diagnostics,
) {
	if apiRule == nil {
		return
	}

	if id := apiRule.GetID(); id != nil {
		data.ID = types.StringValue(*id)
	} else {
		data.ID = types.StringNull()
	}

	if name := apiRule.GetName(); name != nil {
		data.Name = types.StringValue(*name)
	} else {
		data.Name = types.StringNull()
	}

	if expr := apiRule.GetFilterExpr(); expr != nil {
		data.FilterExpr = types.StringValue(*expr)
	} else {
		data.FilterExpr = types.StringNull()
	}

	if action := apiRule.GetAction(); action != nil {
		data.Action = types.StringValue(strings.ToLower(*action))
	} else {
		data.Action = types.StringNull()
	}

	if enabled := apiRule.GetIsEnabled(); enabled != nil {
		data.IsEnabled = types.BoolValue(*enabled)
	} else {
		data.IsEnabled = types.BoolNull()
	}

	if priority := apiRule.GetPriority(); priority != nil {
		data.Priority = types.Int64Value(int64(*priority))
	} else {
		data.Priority = types.Int64Null()
	}

	if note := apiRule.GetNote(); note != nil {
		data.Note = types.StringValue(*note)
	} else {
		data.Note = types.StringNull()
	}

	actionDetails := apiRule.GetActionDetails()
	if len(actionDetails) == 0 {
		data.ActionDetails = types.MapNull(types.StringType)
	} else {
		stringMap := make(map[string]string, len(actionDetails))
		for k, v := range actionDetails {
			stringMap[k] = fmt.Sprint(v)
		}

		value, mapDiags := types.MapValueFrom(ctx, types.StringType, stringMap)
		diags.Append(mapDiags...)
		if !mapDiags.HasError() {
			data.ActionDetails = value
		}
	}
}

func parseBypassActionDetails(params map[string]string) (*operations.StoreFirewallBypassAction, diag.Diagnostics) {
	var diags diag.Diagnostics
	if len(params) == 0 {
		return nil, diags
	}

	action := operations.StoreFirewallBypassAction{}
	if challenge, ok := params["challenge"]; ok {
		value, err := parseBool(challenge)
		if err != nil {
			diags.AddError("Invalid action_details.challenge", err.Error())
			return nil, diags
		}
		action.Challenge = vergecloud.Pointer(value)
	}

	if rlimit, ok := params["rlimit"]; ok {
		value, err := parseBool(rlimit)
		if err != nil {
			diags.AddError("Invalid action_details.rlimit", err.Error())
			return nil, diags
		}
		action.Rlimit = vergecloud.Pointer(value)
	}

	if waf, ok := params["waf"]; ok {
		value, err := parseBool(waf)
		if err != nil {
			diags.AddError("Invalid action_details.waf", err.Error())
			return nil, diags
		}
		action.Waf = vergecloud.Pointer(value)
	}

	return &action, diags
}

func parseUpdateBypassActionDetails(params map[string]string) (*operations.UpdateFirewallBypassAction, diag.Diagnostics) {
	var diags diag.Diagnostics
	if len(params) == 0 {
		return nil, diags
	}

	action := operations.UpdateFirewallBypassAction{}
	if challenge, ok := params["challenge"]; ok {
		value, err := parseBool(challenge)
		if err != nil {
			diags.AddError("Invalid action_details.challenge", err.Error())
			return nil, diags
		}
		action.Challenge = vergecloud.Pointer(value)
	}

	if rlimit, ok := params["rlimit"]; ok {
		value, err := parseBool(rlimit)
		if err != nil {
			diags.AddError("Invalid action_details.rlimit", err.Error())
			return nil, diags
		}
		action.Rlimit = vergecloud.Pointer(value)
	}

	if waf, ok := params["waf"]; ok {
		value, err := parseBool(waf)
		if err != nil {
			diags.AddError("Invalid action_details.waf", err.Error())
			return nil, diags
		}
		action.Waf = vergecloud.Pointer(value)
	}

	return &action, diags
}

func parseChallengeActionDetails(params map[string]string) (*operations.StoreFirewallChallengeAction, diag.Diagnostics) {
	var diags diag.Diagnostics
	if len(params) == 0 {
		return nil, diags
	}

	action := operations.StoreFirewallChallengeAction{}

	if httpsOnly, ok := params["https_only"]; ok {
		value, err := parseBool(httpsOnly)
		if err != nil {
			diags.AddError("Invalid action_details.https_only", err.Error())
			return nil, diags
		}
		action.HTTPSOnly = vergecloud.Pointer(value)
	}

	if ttl, ok := params["ttl"]; ok {
		value, err := parseInt64(ttl)
		if err != nil {
			diags.AddError("Invalid action_details.ttl", err.Error())
			return nil, diags
		}
		action.TTL = vergecloud.Pointer(value)
	}

	if mode, ok := params["mode"]; ok {
		value, err := parseInt64(mode)
		if err != nil {
			diags.AddError("Invalid action_details.mode", err.Error())
			return nil, diags
		}
		storeMode := operations.StoreFirewallMode(value)
		action.Mode = &storeMode
	}

	return &action, diags
}

func parseUpdateChallengeActionDetails(params map[string]string) (*operations.UpdateFirewallChallengeAction, diag.Diagnostics) {
	var diags diag.Diagnostics
	if len(params) == 0 {
		return nil, diags
	}

	action := operations.UpdateFirewallChallengeAction{}

	if httpsOnly, ok := params["https_only"]; ok {
		value, err := parseBool(httpsOnly)
		if err != nil {
			diags.AddError("Invalid action_details.https_only", err.Error())
			return nil, diags
		}
		action.HTTPSOnly = vergecloud.Pointer(value)
	}

	if ttl, ok := params["ttl"]; ok {
		value, err := parseInt64(ttl)
		if err != nil {
			diags.AddError("Invalid action_details.ttl", err.Error())
			return nil, diags
		}
		action.TTL = vergecloud.Pointer(value)
	}

	if mode, ok := params["mode"]; ok {
		value, err := parseInt64(mode)
		if err != nil {
			diags.AddError("Invalid action_details.mode", err.Error())
			return nil, diags
		}
		updateMode := operations.UpdateFirewallMode(value)
		action.Mode = &updateMode
	}

	return &action, diags
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("value %q cannot be parsed as a boolean", value)
	}
}

func parseInt64(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("expected integer value but received empty string")
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("value %q cannot be parsed as an integer: %w", value, err)
	}
	return parsed, nil
}

func isFirewallRuleNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
