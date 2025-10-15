package provider

import (
	"context"
	"errors"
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
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
)

var (
	_ resource.Resource                = &DdosRuleResource{}
	_ resource.ResourceWithImportState = &DdosRuleResource{}
)

func NewDdosRuleResource() resource.Resource {
	return &DdosRuleResource{}
}

type DdosRuleResource struct {
	client *vergecloud.VergeCloud
}

type DdosRuleResourceModel struct {
	DomainName  types.String `tfsdk:"domain_name"`
	ID          types.String `tfsdk:"id"`
	URLPattern  types.String `tfsdk:"url_pattern"`
	Action      types.String `tfsdk:"action"`
	Description types.String `tfsdk:"description"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	Sources     types.List   `tfsdk:"sources"`
}

func (r *DdosRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_rule"
}

func (r *DdosRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a VergeCloud DDoS protection rule.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name the rule belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS rule identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"url_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Glob-style URL pattern matched by this rule.",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action applied when the rule matches (`protect` or `passthrough`).",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional description for the rule.",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled.",
			},
			"sources": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Optional list of source IPs or CIDR blocks targeted by the rule.",
			},
		},
	}
}

func (r *DdosRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud, got: %T", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *DdosRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DdosRuleResourceModel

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
	actionEnum, err := mapCreateAction(data.Action.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid Action", err.Error())
		return
	}

	request := operations.DdosRuleCreate{
		Action:     actionEnum,
		URLPattern: data.URLPattern.ValueString(),
	}

	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		reqDescription := data.Description.ValueString()
		request.Description = vergecloud.Pointer(reqDescription)
	}

	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		reqEnabled := data.IsEnabled.ValueBool()
		request.IsEnabled = vergecloud.Pointer(reqEnabled)
	}

	if !data.Sources.IsNull() && !data.Sources.IsUnknown() {
		var sources []string
		diags := data.Sources.ElementsAs(ctx, &sources, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		if len(sources) > 0 {
			request.Sources = sources
		}
	}

	apiResp, err := r.client.Ddos.CreateRule(
		ctx,
		domain,
		request,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DDoS rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDdosRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create DDoS rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseDdosRuleBody.Data
	r.applyAPIRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	data.DomainName = types.StringValue(domain)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DdosRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DdosRuleResourceModel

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

	apiResp, err := r.client.Ddos.GetRule(
		ctx,
		domain,
		id,
	)
	if err != nil {
		if isDdosRuleNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DDoS rule: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDdosRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read DDoS rule: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseDdosRuleBody.Data
	r.applyAPIRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DdosRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data DdosRuleResourceModel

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
	id := data.ID.ValueString()

	request := operations.DdosRuleUpdate{}

	if !data.Action.IsNull() && !data.Action.IsUnknown() {
		actionEnum, err := mapUpdateAction(data.Action.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid Action", err.Error())
			return
		}
		request.Action = actionEnum
	}

	if !data.URLPattern.IsNull() && !data.URLPattern.IsUnknown() {
		pattern := data.URLPattern.ValueString()
		request.URLPattern = &pattern
	}

	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		desc := data.Description.ValueString()
		request.Description = &desc
	}

	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		enabled := data.IsEnabled.ValueBool()
		request.IsEnabled = vergecloud.Pointer(enabled)
	}

	if !data.Sources.IsNull() && !data.Sources.IsUnknown() {
		var sources []string
		diags := data.Sources.ElementsAs(ctx, &sources, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		request.Sources = sources
	}

	_, err := r.client.Ddos.UpdateRule(
		ctx,
		domain,
		id,
		request,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DDoS rule: %v", err),
		)
		return
	}

	apiResp, err := r.client.Ddos.GetRule(
		ctx,
		domain,
		id,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to refresh DDoS rule after update: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDdosRuleBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to refresh DDoS rule after update: empty response payload.",
		)
		return
	}

	rule := apiResp.HumaResponseDdosRuleBody.Data
	r.applyAPIRule(ctx, &rule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DdosRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DdosRuleResourceModel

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

	_, err := r.client.Ddos.DeleteRule(
		ctx,
		domain,
		id,
	)
	if err != nil && !isDdosRuleNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete DDoS rule: %v", err),
		)
	}
}

func (r *DdosRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:ddos_rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *DdosRuleResource) applyAPIRule(
	ctx context.Context,
	apiRule *components.DdosRule,
	data *DdosRuleResourceModel,
	diags *diag.Diagnostics,
) {
	if apiRule == nil {
		return
	}

	data.ID = stringValue(apiRule.GetID())
	data.URLPattern = stringValue(apiRule.GetURLPattern())
	data.Action = stringValue(apiRule.GetAction())
	data.Description = stringValue(apiRule.GetDescription())
	data.IsEnabled = boolValue(apiRule.GetIsEnabled())

	sources := apiRule.GetSources()
	if sources == nil || !sources.IsSet() || sources.IsNull() {
		data.Sources = types.ListNull(types.StringType)
	} else {
		values, ok := sources.GetOrZero()
		if ok {
			list, listDiags := types.ListValueFrom(ctx, types.StringType, values)
			diags.Append(listDiags...)
			if !listDiags.HasError() {
				data.Sources = list
			}
		} else {
			data.Sources = types.ListNull(types.StringType)
		}
	}
}

func mapCreateAction(action string) (operations.CreateDdosProtectionRulesAction, error) {
	switch strings.ToLower(action) {
	case "protect":
		return operations.CreateDdosProtectionRulesActionProtect, nil
	case "passthrough":
		return operations.CreateDdosProtectionRulesActionPassthrough, nil
	default:
		return "", fmt.Errorf("unsupported action %q. Valid values are \"protect\" or \"passthrough\"", action)
	}
}

func mapUpdateAction(action string) (*operations.UpdateDdosProtectionRuleAction, error) {
	switch strings.ToLower(action) {
	case "protect":
		value := operations.UpdateDdosProtectionRuleActionProtect
		return &value, nil
	case "passthrough":
		value := operations.UpdateDdosProtectionRuleActionPassthrough
		return &value, nil
	default:
		return nil, fmt.Errorf("unsupported action %q. Valid values are \"protect\" or \"passthrough\"", action)
	}
}

func stringValue(ptr *string) types.String {
	if ptr == nil {
		return types.StringNull()
	}
	return types.StringValue(*ptr)
}

func boolValue(ptr *bool) types.Bool {
	if ptr == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*ptr)
}

func isDdosRuleNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
