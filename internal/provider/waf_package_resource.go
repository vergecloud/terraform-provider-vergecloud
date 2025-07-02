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
var _ resource.Resource = &WAFPackageResource{}
var _ resource.ResourceWithImportState = &WAFPackageResource{}

func NewWAFPackageResource() resource.Resource {
	return &WAFPackageResource{}
}

// WAFPackageResource defines the resource implementation.
type WAFPackageResource struct {
	client *client.Client
}

// WAFPackageResourceModel describes the resource data model.
type WAFPackageResourceModel struct {
	ID               types.String `tfsdk:"id"`
	DomainName       types.String `tfsdk:"domain_name"`
	PackageID        types.String `tfsdk:"package_id"`
	Name             types.String `tfsdk:"name"`
	IsEnabled        types.Bool   `tfsdk:"is_enabled"`
	PackageProvider  types.String `tfsdk:"package_provider"`
	DisabledRules    types.List   `tfsdk:"disabled_rules"`
	DisabledRulesets types.List   `tfsdk:"disabled_rulesets"`
	Params           types.Map    `tfsdk:"params"`
	ParamsSchema     types.Map    `tfsdk:"params_schema"`
}

func (r *WAFPackageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_waf_package"
}

func (r *WAFPackageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			"package_provider": schema.StringAttribute{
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

func (r *WAFPackageResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WAFPackageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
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
	path := r.client.BuildPath("/v1/waf/{domain}/packages", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &wafPackage)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create WAF package, got error: %s", err))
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

func (r *WAFPackageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WAFPackageResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get WAF package from API
	var wafPackage models.WAFPackage
	path := r.client.BuildPath("/v1/waf/{domain}/packages/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.PackageID.ValueString(),
	})

	err := r.client.Get(ctx, path, &wafPackage)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read WAF package, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapWAFPackageToModel(ctx, &wafPackage, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Helper function to map WAF package to model
func (r *WAFPackageResource) mapWAFPackageToModel(ctx context.Context, wafPackage *models.WAFPackage, data *WAFPackageResourceModel, diagnostics *diag.Diagnostics) {
	data.ID = types.StringValue(wafPackage.ID)
	data.PackageID = types.StringValue(wafPackage.ID)
	data.Name = types.StringValue(wafPackage.Name)
	data.IsEnabled = types.BoolValue(wafPackage.IsEnabled)
	data.PackageProvider = types.StringValue(wafPackage.Provider)

	// Convert disabled rules to list
	if wafPackage.DisabledRules != nil {
		disabledRules := make([]types.String, len(wafPackage.DisabledRules))
		for i, rule := range wafPackage.DisabledRules {
			disabledRules[i] = types.StringValue(rule)
		}
		disabledRulesList, diags := types.ListValueFrom(ctx, types.StringType, disabledRules)
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return
		}
		data.DisabledRules = disabledRulesList
	}

	// Convert disabled rulesets to list
	if wafPackage.DisabledRulesets != nil {
		disabledRulesets := make([]types.String, len(wafPackage.DisabledRulesets))
		for i, ruleset := range wafPackage.DisabledRulesets {
			disabledRulesets[i] = types.StringValue(ruleset)
		}
		disabledRulesetsList, diags := types.ListValueFrom(ctx, types.StringType, disabledRulesets)
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return
		}
		data.DisabledRulesets = disabledRulesetsList
	}

	// Convert params to map
	if wafPackage.Params != nil {
		paramsMap := make(map[string]string)
		for k, v := range wafPackage.Params {
			if str, ok := v.(string); ok {
				paramsMap[k] = str
			}
		}
		paramsValue, diags := types.MapValueFrom(ctx, types.StringType, paramsMap)
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return
		}
		data.Params = paramsValue
	}

	// Convert params schema to map
	if wafPackage.ParamsSchema != nil {
		paramsSchemaMap := make(map[string]string)
		for k, v := range wafPackage.ParamsSchema {
			if str, ok := v.(string); ok {
				paramsSchemaMap[k] = str
			}
		}
		paramsSchemaValue, diags := types.MapValueFrom(ctx, types.StringType, paramsSchemaMap)
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return
		}
		data.ParamsSchema = paramsSchemaValue
	}
}

func (r *WAFPackageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data WAFPackageResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert disabled rules from list
	var disabledRules []string
	if !data.DisabledRules.IsNull() && !data.DisabledRules.IsUnknown() {
		resp.Diagnostics.Append(data.DisabledRules.ElementsAs(ctx, &disabledRules, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Convert disabled rulesets from list
	var disabledRulesets []string
	if !data.DisabledRulesets.IsNull() && !data.DisabledRulesets.IsUnknown() {
		resp.Diagnostics.Append(data.DisabledRulesets.ElementsAs(ctx, &disabledRulesets, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Convert params from map
	var params map[string]interface{}
	if !data.Params.IsNull() && !data.Params.IsUnknown() {
		paramsMap := make(map[string]string)
		resp.Diagnostics.Append(data.Params.ElementsAs(ctx, &paramsMap, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		params = make(map[string]interface{})
		for k, v := range paramsMap {
			params[k] = v
		}
	}

	// Create API request
	updateReq := models.UpdateWAFPackageRequest{
		IsEnabled:        &[]bool{data.IsEnabled.ValueBool()}[0],
		DisabledRules:    disabledRules,
		DisabledRulesets: disabledRulesets,
		Params:           params,
	}

	// Call API
	var wafPackage models.WAFPackage
	path := r.client.BuildPath("/v1/waf/{domain}/packages/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.PackageID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &wafPackage)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update WAF package, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapWAFPackageToModel(ctx, &wafPackage, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WAFPackageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WAFPackageResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete WAF package via API
	path := r.client.BuildPath("/v1/waf/{domain}/packages/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.PackageID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete WAF package, got error: %s", err))
		return
	}
}

func (r *WAFPackageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("package_id"), req, resp)
}
