package provider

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
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &DdosRuleResource{}
	_ resource.ResourceWithImportState = &DdosRuleResource{}
)

// DdosRuleResourceFactory creates a DDoS rule resource.
func DdosRuleResourceFactory() resource.Resource {
	return &DdosRuleResource{}
}

// DdosRuleResource defines the resource implementation.
type DdosRuleResource struct {
	client *client.Client
}

// DdosRuleResourceModel describes the resource data model.
type DdosRuleResourceModel struct {
	DomainName  types.String `tfsdk:"domain_name"`
	ID          types.String `tfsdk:"id"`
	URLPattern  types.String `tfsdk:"url_pattern"`
	Action      types.String `tfsdk:"action"`
	Description types.String `tfsdk:"description"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	Sources     types.List   `tfsdk:"sources"`
}

// Metadata sets the resource type name.
func (r *DdosRuleResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_rule"
}

// Schema defines the schema for the resource.
func (r *DdosRuleResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DDoS protection rule for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS rule identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"url_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "URL pattern to match for this rule",
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Action to take when rule matches (allow, block, challenge)",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Description of the DDoS rule",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Enable this DDoS rule",
			},
			"sources": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of source IPs or CIDR blocks to apply this rule to",
			},
		},
	}
}

// Configure configures the resource.
func (r *DdosRuleResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates a new DDoS rule resource.
func (r *DdosRuleResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DdosRuleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildDdosRuleRequest(&data)

	// Create DDoS rule
	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/rules", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var ddosRule models.DdosRule
	err := r.client.Post(ctx, path, requestBody, &ddosRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DDoS rule, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosRuleToModel(ctx, &ddosRule, &data)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads the DDoS rule resource.
func (r *DdosRuleResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DdosRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get DDoS rule from API
	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	var ddosRule models.DdosRule
	err := r.client.Get(ctx, path, &ddosRule)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DDoS rule, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosRuleToModel(ctx, &ddosRule, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates the DDoS rule resource.
func (r *DdosRuleResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data DdosRuleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildDdosRuleRequest(&data)

	// Update DDoS rule
	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	var ddosRule models.DdosRule
	err := r.client.Patch(ctx, path, requestBody, &ddosRule)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DDoS rule, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosRuleToModel(ctx, &ddosRule, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes the DDoS rule resource.
func (r *DdosRuleResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DdosRuleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/rules/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete DDoS rule, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing DDoS rule resource.
func (r *DdosRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:ddos_rule_id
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

// Helper methods

// buildDdosRuleRequest builds the request body for DDoS rule API calls.
func (r *DdosRuleResource) buildDdosRuleRequest(data *DdosRuleResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"url_pattern": data.URLPattern.ValueString(),
		"action":      data.Action.ValueString(),
	}

	if !data.Description.IsNull() {
		request["description"] = data.Description.ValueString()
	}

	if !data.IsEnabled.IsNull() {
		request["is_enabled"] = data.IsEnabled.ValueBool()
	}

	if !data.Sources.IsNull() {
		var sources []string
		data.Sources.ElementsAs(context.Background(), &sources, false)
		request["sources"] = sources
	}

	return request
}

// mapDdosRuleToModel maps DDoS rule API response to the Terraform model.
func (r *DdosRuleResource) mapDdosRuleToModel(
	ctx context.Context,
	ddosRule *models.DdosRule,
	data *DdosRuleResourceModel,
) {
	data.ID = types.StringValue(ddosRule.ID)
	data.URLPattern = types.StringValue(ddosRule.URLPattern)
	data.Action = types.StringValue(ddosRule.Action)
	data.Description = types.StringValue(ddosRule.Description)
	data.IsEnabled = types.BoolValue(ddosRule.IsEnabled)

	if len(ddosRule.Sources) > 0 {
		sources, _ := types.ListValueFrom(ctx, types.StringType, ddosRule.Sources)
		data.Sources = sources
	}
}
