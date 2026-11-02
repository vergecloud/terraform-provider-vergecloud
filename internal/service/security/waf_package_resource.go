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
	_ resource.Resource                = &WAFPackageResource{}
	_ resource.ResourceWithImportState = &WAFPackageResource{}
)

// WAFPackageResourceFactory creates a WAF package resource.
func WAFPackageResourceFactory() resource.Resource {
	return &WAFPackageResource{}
}

// WAFPackageResource defines the resource implementation.
type WAFPackageResource struct {
	client *client.Client
}

// WAFPackageResourceModel describes the resource data model.
type WAFPackageResourceModel struct {
	DisabledRules    types.List   `tfsdk:"disabled_rules"`
	DisabledRulesets types.List   `tfsdk:"disabled_rulesets"`
	Params           types.Map    `tfsdk:"params"`
	ParamsSchema     types.Map    `tfsdk:"params_schema"`
	ID               types.String `tfsdk:"id"`
	DomainName       types.String `tfsdk:"domain_name"`
	PackageID        types.String `tfsdk:"package_id"`
	Name             types.String `tfsdk:"name"`
	PackageVendor    types.String `tfsdk:"package_vendor"`
	IsEnabled        types.Bool   `tfsdk:"is_enabled"`
}

// Metadata returns the metadata for the WAF package resource.
func (r *WAFPackageResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_package"
}

// Schema defines the schema for the WAF package resource.
func (r *WAFPackageResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF package resource for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF package identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name for the WAF package",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"package_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "WAF package ID to enable",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Name of the WAF package",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the WAF package is enabled",
			},
			"package_vendor": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Provider of the WAF package",
			},
			"disabled_rules": schema.ListAttribute{
				Optional:            true,
				MarkdownDescription: "List of disabled rule IDs",
				ElementType:         types.StringType,
			},
			"disabled_rulesets": schema.ListAttribute{
				Optional:            true,
				MarkdownDescription: "List of disabled ruleset IDs",
				ElementType:         types.StringType,
			},
			"params": schema.MapAttribute{
				Optional:            true,
				MarkdownDescription: "Parameters for the WAF package",
				ElementType:         types.StringType,
			},
			"params_schema": schema.MapAttribute{
				Computed:            true,
				MarkdownDescription: "Schema for the WAF package parameters",
				ElementType:         types.StringType,
			},
		},
	}
}

// Configure sets up the resource with the provider client.
func (r *WAFPackageResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// Create creates a new WAF package.
func (r *WAFPackageResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data WAFPackageResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateWAFPackageRequest{
		ID: data.PackageID.ValueString(),
	}

	// Call API
	var wafPackage models.WAFPackage

	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/packages", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &wafPackage)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create WAF package, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapWAFPackageToModel(ctx, &wafPackage, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a WAF package from the API.
func (r *WAFPackageResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data       WAFPackageResourceModel
		wafPackage models.WAFPackage
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/waf/{domain}/packages/{id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*WAFPackageResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain": d.DomainName.ValueString(),
				"id":     d.PackageID.ValueString(),
			}
		},
		ResourceName: "WAF package",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			wafPackage, ok := apiResponse.(*models.WAFPackage)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to WAFPackage model",
				)
				return
			}
			model, ok := data.(*WAFPackageResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to WAFPackageResourceModel",
				)
				return
			}
			r.mapWAFPackageToModel(ctx, wafPackage, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &wafPackage)
}

// Delete deletes a WAF package from the API.
func (r *WAFPackageResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data WAFPackageResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete WAF package via API
	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/packages/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.PackageID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete WAF package, got error: %s", err),
		)

		return
	}
}

// ImportState imports a WAF package from the API.
func (r *WAFPackageResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("package_id"), req, resp)
}

// Update updates a WAF package with new configuration.
func (r *WAFPackageResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data WAFPackageResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Prepare update request data
	updateReq, success := r.prepareUpdateRequest(ctx, &data, resp)
	if !success {
		return
	}

	// Execute API update
	wafPackage, success := r.executeUpdate(ctx, &data, updateReq, resp)
	if !success {
		return
	}

	// Update model and save state
	r.finalizeUpdate(ctx, wafPackage, &data, resp)
}

// mapWAFPackageToModel maps WAF package to model with reduced complexity.
func (r *WAFPackageResource) mapWAFPackageToModel(
	ctx context.Context,
	wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel,
	diagnostics *diag.Diagnostics,
) {
	// Map basic fields
	r.mapBasicFields(wafPackage, data)

	// Map complex fields with error handling
	r.mapDisabledRules(ctx, wafPackage, data, diagnostics)

	if diagnostics.HasError() {
		return
	}

	r.mapDisabledRulesets(ctx, wafPackage, data, diagnostics)

	if diagnostics.HasError() {
		return
	}

	r.mapParams(ctx, wafPackage, data, diagnostics)

	if diagnostics.HasError() {
		return
	}

	r.mapParamsSchema(ctx, wafPackage, data, diagnostics)
}

// mapBasicFields maps simple string and boolean fields.
func (r *WAFPackageResource) mapBasicFields(
	wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel,
) {
	data.ID = types.StringValue(wafPackage.ID)
	data.PackageID = types.StringValue(wafPackage.ID)
	data.Name = types.StringValue(wafPackage.Name)
	data.IsEnabled = types.BoolValue(wafPackage.IsEnabled)
	data.PackageVendor = types.StringValue(wafPackage.PackageVendor)
}

// mapDisabledRules converts disabled rules to Terraform list.
func (r *WAFPackageResource) mapDisabledRules(ctx context.Context, wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel, diagnostics *diag.Diagnostics,
) {
	if wafPackage.DisabledRules == nil {
		return
	}

	disabledRules := make([]types.String, len(wafPackage.DisabledRules))
	for i, rule := range wafPackage.DisabledRules {
		disabledRules[i] = types.StringValue(rule)
	}

	disabledRulesList, diags := types.ListValueFrom(ctx, types.StringType, disabledRules)
	diagnostics.Append(diags...)

	if !diagnostics.HasError() {
		data.DisabledRules = disabledRulesList
	}
}

// mapDisabledRulesets converts disabled rulesets to Terraform list.
func (r *WAFPackageResource) mapDisabledRulesets(ctx context.Context, wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel, diagnostics *diag.Diagnostics,
) {
	if wafPackage.DisabledRulesets == nil {
		return
	}

	disabledRulesets := make([]types.String, len(wafPackage.DisabledRulesets))
	for i, ruleset := range wafPackage.DisabledRulesets {
		disabledRulesets[i] = types.StringValue(ruleset)
	}

	disabledRulesetsList, diags := types.ListValueFrom(ctx, types.StringType, disabledRulesets)
	diagnostics.Append(diags...)

	if !diagnostics.HasError() {
		data.DisabledRulesets = disabledRulesetsList
	}
}

// mapParams converts params to Terraform map.
func (r *WAFPackageResource) mapParams(ctx context.Context, wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel, diagnostics *diag.Diagnostics,
) {
	if wafPackage.Params == nil {
		return
	}

	paramsMap := r.convertInterfaceMapToStringMap(wafPackage.Params)
	paramsValue, diags := types.MapValueFrom(ctx, types.StringType, paramsMap)
	diagnostics.Append(diags...)

	if !diagnostics.HasError() {
		data.Params = paramsValue
	}
}

// mapParamsSchema converts params schema to Terraform map.
func (r *WAFPackageResource) mapParamsSchema(ctx context.Context, wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel, diagnostics *diag.Diagnostics,
) {
	if wafPackage.ParamsSchema == nil {
		return
	}

	paramsSchemaMap := r.convertInterfaceMapToStringMap(wafPackage.ParamsSchema)
	paramsSchemaValue, diags := types.MapValueFrom(ctx, types.StringType, paramsSchemaMap)
	diagnostics.Append(diags...)

	if !diagnostics.HasError() {
		data.ParamsSchema = paramsSchemaValue
	}
}

// convertInterfaceMapToStringMap safely converts map[string]any to map[string]string.
func (r *WAFPackageResource) convertInterfaceMapToStringMap(
	input map[string]any,
) map[string]string {
	result := make(map[string]string)
	for k, v := range input {
		if str, ok := v.(string); ok {
			result[k] = str
		}
	}

	return result
}

// prepareUpdateRequest converts Terraform data to API request format.
func (r *WAFPackageResource) prepareUpdateRequest(
	ctx context.Context, data *WAFPackageResourceModel, resp *resource.UpdateResponse,
) (*models.UpdateWAFPackageRequest, bool) {
	// Convert disabled rules from list
	disabledRules, success := r.convertDisabledRules(ctx, data, resp)
	if !success {
		return nil, false
	}

	// Convert disabled rulesets from list
	disabledRulesets, success := r.convertDisabledRulesets(ctx, data, resp)
	if !success {
		return nil, false
	}

	// Convert params from map
	params, success := r.convertParams(ctx, data, resp)
	if !success {
		return nil, false
	}

	// Create API request
	updateReq := &models.UpdateWAFPackageRequest{
		IsEnabled:        &[]bool{data.IsEnabled.ValueBool()}[0],
		DisabledRules:    disabledRules,
		DisabledRulesets: disabledRulesets,
		Params:           params,
	}

	return updateReq, true
}

// convertDisabledRules converts disabled rules from Terraform list to Go slice.
func (r *WAFPackageResource) convertDisabledRules(
	ctx context.Context, data *WAFPackageResourceModel, resp *resource.UpdateResponse,
) ([]string, bool) {
	var disabledRules []string
	if !data.DisabledRules.IsNull() && !data.DisabledRules.IsUnknown() {
		resp.Diagnostics.Append(data.DisabledRules.ElementsAs(ctx, &disabledRules, false)...)

		if resp.Diagnostics.HasError() {
			return nil, false
		}
	}

	return disabledRules, true
}

// convertDisabledRulesets converts disabled rulesets from Terraform list to Go slice.
func (r *WAFPackageResource) convertDisabledRulesets(
	ctx context.Context, data *WAFPackageResourceModel, resp *resource.UpdateResponse,
) ([]string, bool) {
	var disabledRulesets []string
	if !data.DisabledRulesets.IsNull() && !data.DisabledRulesets.IsUnknown() {
		resp.Diagnostics.Append(data.DisabledRulesets.ElementsAs(ctx, &disabledRulesets, false)...)

		if resp.Diagnostics.HasError() {
			return nil, false
		}
	}

	return disabledRulesets, true
}

// convertParams converts params from Terraform map to Go map.
func (r *WAFPackageResource) convertParams(
	ctx context.Context, data *WAFPackageResourceModel, resp *resource.UpdateResponse,
) (map[string]any, bool) {
	var params map[string]any
	if !data.Params.IsNull() && !data.Params.IsUnknown() {
		paramsMap := make(map[string]string)
		resp.Diagnostics.Append(data.Params.ElementsAs(ctx, &paramsMap, false)...)

		if resp.Diagnostics.HasError() {
			return nil, false
		}

		params = make(map[string]any)
		for k, v := range paramsMap {
			params[k] = v
		}
	}

	return params, true
}

// executeUpdate performs the API call to update the WAF package.
func (r *WAFPackageResource) executeUpdate(
	ctx context.Context, data *WAFPackageResourceModel,
	updateReq *models.UpdateWAFPackageRequest, resp *resource.UpdateResponse,
) (*models.WAFPackage, bool) {
	var wafPackage models.WAFPackage

	path := r.client.BuildPath(
		"/cdn/v1/waf/{domain}/packages/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.PackageID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &wafPackage)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF package, got error: %s", err),
		)

		return nil, false
	}

	return &wafPackage, true
}

// finalizeUpdate maps the API response back to the model and saves state.
func (r *WAFPackageResource) finalizeUpdate(
	ctx context.Context,
	wafPackage *models.WAFPackage,
	data *WAFPackageResourceModel,
	resp *resource.UpdateResponse,
) {
	// Map response back to schema
	r.mapWAFPackageToModel(ctx, wafPackage, data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
