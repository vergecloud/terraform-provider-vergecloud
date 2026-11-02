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
var (
	_ resource.Resource                = &WAFRuleResource{}
	_ resource.ResourceWithImportState = &WAFRuleResource{}
)

// WAFRuleResourceFactory creates a WAF rule resource.
func WAFRuleResourceFactory() resource.Resource {
	return &WAFRuleResource{}
}

// WAFRuleResource defines the resource implementation.
type WAFRuleResource struct {
	client *client.Client
}

// WAFRuleResourceModel describes the resource data model.
type WAFRuleResourceModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	RuleID     types.String `tfsdk:"rule_id"`
	Action     types.String `tfsdk:"action"`
	IsEnabled  types.Bool   `tfsdk:"is_enabled"`
}

// Metadata returns the metadata for the WAF rule resource.
func (r *WAFRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_rule"
}

// Schema returns the schema for the WAF rule resource.
func (r *WAFRuleResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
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
				Optional: true,
				MarkdownDescription: "Action to take when rule matches " +
					"(allow, block, challenge, js_challenge, managed_challenge, log)",
			},
		},
	}
}

// Configure configures the WAF rule resource.
func (r *WAFRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// Create creates a WAF rule in the API.
func (r *WAFRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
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

	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/rules", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &wafRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create WAF rule, got error: %s", err),
		)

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

// Read reads a WAF rule from the API.
func (r *WAFRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data    WAFRuleResourceModel
		wafRule models.WAFRule
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/waf/{domain}/rules/{id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*WAFRuleResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain": d.DomainName.ValueString(),
				"id":     d.ID.ValueString(),
			}
		},
		ResourceName: "WAF rule",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			wafRule, ok := apiResponse.(*models.WAFRule)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to WAFRule model",
				)
				return
			}
			model, ok := data.(*WAFRuleResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to WAFRuleResourceModel",
				)
				return
			}
			r.mapWAFRuleToModel(ctx, wafRule, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &wafRule)
}

// Update updates a WAF rule in the API.
func (r *WAFRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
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

	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &wafRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF rule, got error: %s", err),
		)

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

// Delete deletes a WAF rule from the API.
func (r *WAFRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data WAFRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete WAF rule via API
	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete WAF rule, got error: %s", err),
		)

		return
	}
}

// ImportState imports a WAF rule from the API.
func (r *WAFRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:waf_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:waf_rule_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapWAFRuleToModel maps a WAFRule API response to the Terraform model.
func (r *WAFRuleResource) mapWAFRuleToModel(
	_ context.Context,
	wr *models.WAFRule,
	data *WAFRuleResourceModel,
	_ *diag.Diagnostics,
) {
	data.ID = types.StringValue(wr.ID)
	data.RuleID = types.StringValue(wr.RuleID)
	data.IsEnabled = types.BoolValue(wr.IsEnabled)
	data.Action = types.StringValue(wr.Action)
}
