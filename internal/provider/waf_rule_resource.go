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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &WAFRuleResource{}
var _ resource.ResourceWithImportState = &WAFRuleResource{}

func NewWAFRuleResource() resource.Resource {
	return &WAFRuleResource{}
}

// WAFRuleResource defines the resource implementation.
type WAFRuleResource struct {
	client *client.Client
}

// WAFRuleResourceModel describes the resource data model.
type WAFRuleResourceModel struct {
	ID        types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	RuleID    types.String `tfsdk:"rule_id"`
	IsEnabled types.Bool   `tfsdk:"is_enabled"`
	Action    types.String `tfsdk:"action"`
}

func (r *WAFRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_waf_rule"
}

func (r *WAFRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF rule resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF rule identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rule_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "WAF rule ID to configure",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the WAF rule is enabled",
			},
			"action": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Action to take when rule matches (allow, block, challenge, js_challenge, managed_challenge, log)",
			},
		},
	}
}

func (r *WAFRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *WAFRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WAFRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateWAFRuleRequest{
		RuleID:    data.RuleID.ValueString(),
		IsEnabled: data.IsEnabled.ValueBool(),
		Action:    data.Action.ValueString(),
	}

	// Call API
	var wafRule models.WAFRule
	path := r.client.BuildPath("/v1/waf/{domain}/rules", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &wafRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create WAF rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapWAFRuleToModel(ctx, &wafRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WAFRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get WAF rule from API
	var wafRule models.WAFRule
	path := r.client.BuildPath("/v1/waf/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &wafRule)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read WAF rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapWAFRuleToModel(ctx, &wafRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data WAFRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	isEnabled := data.IsEnabled.ValueBool()
	updateReq := models.UpdateWAFRuleRequest{
		IsEnabled: &isEnabled,
		Action:    data.Action.ValueString(),
	}

	// Call API
	var wafRule models.WAFRule
	path := r.client.BuildPath("/v1/waf/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &wafRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update WAF rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapWAFRuleToModel(ctx, &wafRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WAFRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete WAF rule via API
	path := r.client.BuildPath("/v1/waf/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete WAF rule, got error: %s", err))
		return
	}
}

func (r *WAFRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: domain_name:waf_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:waf_rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapWAFRuleToModel maps a WAFRule API response to the Terraform model
func (r *WAFRuleResource) mapWAFRuleToModel(ctx context.Context, wr *models.WAFRule, data *WAFRuleResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(wr.ID)
	data.RuleID = types.StringValue(wr.RuleID)
	data.IsEnabled = types.BoolValue(wr.IsEnabled)
	data.Action = types.StringValue(wr.Action)
}
