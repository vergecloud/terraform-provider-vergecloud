// Package security implements VergeCloud firewall and account firewall Terraform types.
package security

import (
	"context"
	"fmt"
	"strings"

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
	_ resource.Resource                = &firewallRuleResource{}
	_ resource.ResourceWithImportState = &firewallRuleResource{}
)

// FirewallRuleResource manages a domain firewall rule.
func FirewallRuleResource() resource.Resource {
	return &firewallRuleResource{}
}

type firewallRuleResource struct {
	client *client.Client
}

type firewallRuleModel struct {
	ID            types.String `tfsdk:"id"`
	DomainName    types.String `tfsdk:"domain_name"`
	Name          types.String `tfsdk:"name"`
	FilterExpr    types.String `tfsdk:"filter_expr"`
	Action        types.String `tfsdk:"action"`
	Priority      types.Int64  `tfsdk:"priority"`
	IsEnabled     types.Bool   `tfsdk:"is_enabled"`
	Note          types.String `tfsdk:"note"`
	ActionDetails types.String `tfsdk:"action_details"`
}

func (r *firewallRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (r *firewallRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Firewall rule for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Firewall rule identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the rule belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Rule name.",
			},
			"filter_expr": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Wireshark-like filter expression.",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action to take (allow, block, challenge, js_challenge, ...).",
			},
			"priority": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Rule priority.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled.",
			},
			"note": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free-form note.",
			},
			"action_details": tfhelper.JSONAttribute(
				"Action details object, see the VergeCloud API reference.",
			),
		},
	}
}

func (r *firewallRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *firewallRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data firewallRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandFirewallRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	result, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallRulesStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		FirewallRule(rule).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create firewall rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	data2 := result.GetData()
	flattenFirewallRule(&data2, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data firewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallRulesShow(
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
			fmt.Sprintf("Unable to read firewall rule: %s", sdkErr),
		)
		return
	}

	data2 := result.GetData()
	flattenFirewallRule(&data2, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data firewallRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := expandFirewallRule(data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}

	update := cdn.FirewallRuleUpdate{
		Name:          &rule.Name,
		FilterExpr:    &rule.FilterExpr,
		Action:        &rule.Action,
		Priority:      rule.Priority,
		IsEnabled:     rule.IsEnabled,
		Note:          rule.Note,
		ActionDetails: rule.ActionDetails,
	}

	result, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallRulesUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		FirewallRuleUpdate(update).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update firewall rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	data2 := result.GetData()
	flattenFirewallRule(&data2, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data firewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallRulesDestroy(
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
			fmt.Sprintf("Unable to delete firewall rule: %s", sdkErr),
		)
	}
}

func (r *firewallRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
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

func expandFirewallRule(data firewallRuleModel) (cdn.FirewallRule, error) {
	rule := cdn.FirewallRule{
		Name:       data.Name.ValueString(),
		FilterExpr: data.FilterExpr.ValueString(),
		Action:     data.Action.ValueString(),
	}

	if !data.Priority.IsNull() && !data.Priority.IsUnknown() {
		priority := tfhelper.Int32(data.Priority)
		rule.Priority = &priority
	}

	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		enabled := data.IsEnabled.ValueBool()
		rule.IsEnabled = &enabled
	}

	if !data.Note.IsNull() && !data.Note.IsUnknown() {
		note := data.Note.ValueString()
		rule.Note = &note
	}

	if !data.ActionDetails.IsNull() && !data.ActionDetails.IsUnknown() {
		var details cdn.FirewallActionDetails
		if err := tfhelper.UnmarshalJSON(data.ActionDetails, &details); err != nil {
			return rule, err
		}

		rule.ActionDetails = *cdn.NewNullableFirewallActionDetails(&details)
	}

	return rule, nil
}

func flattenFirewallRule(rule *cdn.FirewallRuleView, data *firewallRuleModel) {
	if rule == nil {
		return
	}

	data.ID = stringValue(rule.Id)
	data.Name = stringValue(rule.Name)
	data.FilterExpr = stringValue(rule.FilterExpr)
	data.Action = stringValue(rule.Action)
	data.Priority = int32Value(rule.Priority)
	data.IsEnabled = boolValue(rule.IsEnabled)
	data.Note = stringValue(rule.Note)
	data.ActionDetails = tfhelper.JSONStringOrNull(rule.ActionDetails)
}

func stringValue(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}

	return types.StringValue(*value)
}

func int32Value(value *int32) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}

	return types.Int64Value(int64(*value))
}

func boolValue(value *bool) types.Bool {
	if value == nil {
		return types.BoolNull()
	}

	return types.BoolValue(*value)
}
