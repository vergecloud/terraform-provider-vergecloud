package traffic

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
	_ resource.Resource                = &ddosRuleResource{}
	_ resource.ResourceWithImportState = &ddosRuleResource{}
)

// DdosRuleResource manages a domain DDoS protection rule.
func DdosRuleResource() resource.Resource {
	return &ddosRuleResource{}
}

type ddosRuleResource struct {
	client *client.Client
}

type ddosRuleModel struct {
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	URLPattern  types.String `tfsdk:"url_pattern"`
	Sources     types.List   `tfsdk:"sources"`
	Description types.String `tfsdk:"description"`
	Action      types.String `tfsdk:"action"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
}

func (r *ddosRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_rule"
}

func (r *ddosRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DDoS protection rule for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS rule identifier.",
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
				MarkdownDescription: "Traffic sources the rule applies to.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Free-form description.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"action": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Action to take (block, challenge, ...).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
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

func (r *ddosRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *ddosRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data ddosRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().DDoSAPI.
		DdosRulesStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		DdosRule(expandDdosRule(data)).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DDoS rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	created := result.GetData()
	flattenDdosRule(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data ddosRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().DDoSAPI.
		DdosRulesShow(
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
			fmt.Sprintf("Unable to read DDoS rule: %s", sdkErr),
		)
		return
	}

	rule := result.GetData()
	flattenDdosRule(&rule, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data ddosRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().DDoSAPI.
		DdosRulesUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		DdosRule(expandDdosRule(data)).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DDoS rule: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	updated := result.GetData()
	flattenDdosRule(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data ddosRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().DDoSAPI.
		DdosRulesDestroy(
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
			fmt.Sprintf("Unable to delete DDoS rule: %s", sdkErr),
		)
	}
}

func (r *ddosRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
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

func expandDdosRule(data ddosRuleModel) cdn.DdosRule {
	return cdn.DdosRule{
		UrlPattern:  tfhelper.StringPtr(data.URLPattern),
		Sources:     expandStringList(data.Sources),
		Description: tfhelper.StringPtr(data.Description),
		Action:      tfhelper.StringPtr(data.Action),
		IsEnabled:   tfhelper.BoolPtr(data.IsEnabled),
	}
}

func flattenDdosRule(rule *cdn.DdosRule, data *ddosRuleModel) {
	if rule == nil {
		return
	}

	data.ID = tfhelper.StringValue(rule.Id)
	data.URLPattern = tfhelper.StringValue(rule.UrlPattern)
	data.Sources = flattenStringList(rule.Sources)
	data.Description = tfhelper.StringValue(rule.Description)
	data.Action = tfhelper.StringValue(rule.Action)
	data.IsEnabled = tfhelper.BoolValue(rule.IsEnabled)
}
