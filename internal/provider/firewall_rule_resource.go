package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &FirewallRuleResource{}
	_ resource.ResourceWithImportState = &FirewallRuleResource{}
)

// FirewallRuleResourceFactory creates a firewall rule resource.
func FirewallRuleResourceFactory() resource.Resource {
	return &FirewallRuleResource{}
}

// FirewallRuleResource defines the resource implementation.
type FirewallRuleResource struct {
	client *client.Client
}

// FirewallRuleResourceModel describes the resource data model.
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

// Metadata sets the resource type name.
func (r *FirewallRuleResource) Metadata(
	_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

// Schema defines the schema for the firewall rule resource.
func (r *FirewallRuleResource) Schema(
	_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Firewall rule resource for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Firewall rule identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name for the firewall rule",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of the firewall rule",
			},
			"filter_expr": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Filter expression for the firewall rule",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action to take when rule matches (allow, block, challenge, js_challenge, managed_challenge)",
			},
			"action_details": schema.MapAttribute{
				Optional:            true,
				MarkdownDescription: "Additional details for the action",
				ElementType:         types.StringType,
			},
			"is_enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether the firewall rule is enabled",
			},
			"priority": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Priority of the firewall rule (lower numbers have higher priority)",
			},
			"note": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Note or description for the firewall rule",
			},
		},
	}
}

// Configure sets up the firewall rule resource with the provider client.
func (r *FirewallRuleResource) Configure(
	_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse,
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

// Create creates a new firewall rule resource.
func (r *FirewallRuleResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data FirewallRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert action_details map to map[string]any
	actionDetails, ok := r.convertActionDetails(ctx, &data, &resp.Diagnostics)
	if !ok {
		return
	}

	// Create API request
	createReq := models.CreateFirewallRuleRequest{
		Name:          data.Name.ValueString(),
		FilterExpr:    data.FilterExpr.ValueString(),
		Action:        data.Action.ValueString(),
		ActionDetails: actionDetails,
		IsEnabled:     data.IsEnabled.ValueBool(),
		Priority:      int(data.Priority.ValueInt64()),
		Note:          data.Note.ValueString(),
	}

	// Call API
	var rule models.FirewallRule

	path := r.client.BuildPath(
		"/cdn/v1/firewall/{domain}/rules", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &rule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create firewall rule, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	if !r.mapFirewallRuleToModel(ctx, &rule, &data, &resp.Diagnostics) {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a firewall rule from the API.
func (r *FirewallRuleResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data FirewallRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get firewall rule from API
	var rule models.FirewallRule

	path := r.client.BuildPath(
		"/cdn/v1/firewall/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Get(ctx, path, &rule)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall rule, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	if !r.mapFirewallRuleToModel(ctx, &rule, &data, &resp.Diagnostics) {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates a firewall rule in the API.
func (r *FirewallRuleResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data FirewallRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert action_details map to map[string]any
	actionDetails, ok := r.convertActionDetails(ctx, &data, &resp.Diagnostics)
	if !ok {
		return
	}

	// Create API request
	updateReq := models.UpdateFirewallRuleRequest{
		Name:          data.Name.ValueString(),
		FilterExpr:    data.FilterExpr.ValueString(),
		Action:        data.Action.ValueString(),
		ActionDetails: actionDetails,
		IsEnabled:     &[]bool{data.IsEnabled.ValueBool()}[0],
		Priority:      int(data.Priority.ValueInt64()),
		Note:          data.Note.ValueString(),
	}

	// Call API
	var rule models.FirewallRule

	path := r.client.BuildPath(
		"/cdn/v1/firewall/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &rule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update firewall rule, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	if !r.mapFirewallRuleToModel(ctx, &rule, &data, &resp.Diagnostics) {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a firewall rule from the API.
func (r *FirewallRuleResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data FirewallRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete firewall rule via API
	path := r.client.BuildPath(
		"/cdn/v1/firewall/{domain}/rules/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete firewall rule, got error: %s", err),
		)

		return
	}
}

// ImportState imports a firewall rule from the API.
func (r *FirewallRuleResource) ImportState(
	ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// convertActionDetails converts action_details map from Terraform to API format.
func (r *FirewallRuleResource) convertActionDetails(
	ctx context.Context, data *FirewallRuleResourceModel, diags *diag.Diagnostics,
) (map[string]any, bool) {
	var actionDetails map[string]any
	if !data.ActionDetails.IsNull() && !data.ActionDetails.IsUnknown() {
		actionDetailsMap := make(map[string]string)
		diags.Append(data.ActionDetails.ElementsAs(ctx, &actionDetailsMap, false)...)

		if diags.HasError() {
			return nil, false
		}

		actionDetails = make(map[string]any)
		for k, v := range actionDetailsMap {
			actionDetails[k] = v
		}
	}

	return actionDetails, true
}

// mapFirewallRuleToModel maps API response to Terraform model.
func (r *FirewallRuleResource) mapFirewallRuleToModel(
	ctx context.Context,
	rule *models.FirewallRule,
	data *FirewallRuleResourceModel,
	diags *diag.Diagnostics,
) bool {
	data.ID = types.StringValue(rule.ID)
	data.Name = types.StringValue(rule.Name)
	data.FilterExpr = types.StringValue(rule.FilterExpr)
	data.Action = types.StringValue(rule.Action)
	data.IsEnabled = types.BoolValue(rule.IsEnabled)
	data.Priority = types.Int64Value(int64(rule.Priority))
	data.Note = types.StringValue(rule.Note)

	// Convert action details back to map
	if rule.ActionDetails != nil {
		actionDetailsMap := make(map[string]string)
		for k, v := range rule.ActionDetails {
			if str, ok := v.(string); ok {
				actionDetailsMap[k] = str
			}
		}

		actionDetailsValue, diagsLocal := types.MapValueFrom(
			ctx,
			types.StringType,
			actionDetailsMap,
		)
		diags.Append(diagsLocal...)

		if diags.HasError() {
			return false
		}

		data.ActionDetails = actionDetailsValue
	}

	return true
}
