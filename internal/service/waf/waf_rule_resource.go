package waf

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
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &wafRuleResource{}
	_ resource.ResourceWithImportState = &wafRuleResource{}
)

// WafRuleResource manages a domain WAF rule.
func WafRuleResource() resource.Resource {
	return &wafRuleResource{}
}

type wafRuleResource struct {
	client *client.Client
}

type wafRuleModel struct {
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	URLPattern  types.String `tfsdk:"url_pattern"`
	Sources     types.List   `tfsdk:"sources"`
	Action      types.String `tfsdk:"action"`
	Description types.String `tfsdk:"description"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	Exceptions  types.String `tfsdk:"exceptions"`
}

func (r *wafRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_rule"
}

func (r *wafRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF rule for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF rule identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the rule belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"url_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "URL pattern the rule matches.",
			},
			"sources": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Sources the rule applies to.",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action to take (allow, block, challenge, ...).",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free-form description.",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled.",
			},
			"exceptions": tfhelper.JSONAttribute(
				"Rule exceptions array, see the VergeCloud API reference.",
			),
		},
	}
}

func (r *wafRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *wafRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data wafRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandWafRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafRulesStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		WafRule(rule).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create WAF rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenWafRule(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data wafRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafRulesShow(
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
			fmt.Sprintf("Unable to read WAF rule: %s", sdkErr),
		)
		return
	}

	rule := result.GetData()
	flattenWafRule(&rule, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data wafRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandWafRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafRulesUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		WafRule(rule).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenWafRule(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data wafRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().WAFAPI.
		WafRulesDestroy(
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
			fmt.Sprintf("Unable to delete WAF rule: %s", sdkErr),
		)
	}
}

func (r *wafRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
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

func expandWafRule(data wafRuleModel) (cdn.WafRule, error) {
	rule := cdn.WafRule{
		UrlPattern:  tfhelper.StringPtr(data.URLPattern),
		Sources:     wafStringsFromList(data.Sources),
		Action:      tfhelper.StringPtr(data.Action),
		Description: tfhelper.StringPtr(data.Description),
		IsEnabled:   tfhelper.BoolPtr(data.IsEnabled),
	}

	if !data.Exceptions.IsNull() && !data.Exceptions.IsUnknown() {
		var exceptions []cdn.WafRuleExceptionsInner
		if err := tfhelper.UnmarshalJSON(data.Exceptions, &exceptions); err != nil {
			return rule, err
		}

		rule.Exceptions = exceptions
	}

	return rule, nil
}

func flattenWafRule(rule *cdn.WafRuleOutput, data *wafRuleModel) {
	if rule == nil {
		return
	}

	data.ID = tfhelper.StringValue(rule.Id)
	data.URLPattern = tfhelper.StringValue(rule.UrlPattern)
	data.Sources = wafStringList(rule.Sources)
	data.Action = tfhelper.StringValue(rule.Action)
	data.Description = tfhelper.StringValue(rule.Description)
	data.IsEnabled = tfhelper.BoolValue(rule.IsEnabled)
	data.Exceptions = tfhelper.JSONStringOrNull(rule.Exceptions)
}
