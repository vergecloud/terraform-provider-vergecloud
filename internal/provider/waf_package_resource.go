package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
	"github.com/vergecloud/vergecloud-go/optionalnullable"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &WAFPackageResource{}
	_ resource.ResourceWithImportState = &WAFPackageResource{}
)

// NewWAFPackageResource creates a new WAF package resource.
func NewWAFPackageResource() resource.Resource {
	return &WAFPackageResource{}
}

// WAFPackageResource defines the resource implementation.
type WAFPackageResource struct {
	client *vergecloud.VergeCloud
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

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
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

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	domain := data.DomainName.ValueString()
	pkgID := data.PackageID.ValueString()

	payload := components.DomainWafPackage{}
	// Default enable on create unless explicitly provided
	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		payload.IsEnabled = vergecloud.Pointer(data.IsEnabled.ValueBool())
	} else {
		payload.IsEnabled = vergecloud.Pointer(true)
	}

	if rules, ok := r.convertListString(ctx, data.DisabledRules, &resp.Diagnostics); ok {
		payload.DisabledRules = optionalnullable.From(&rules)
	}
	if rulesets, ok := r.convertListString(ctx, data.DisabledRulesets, &resp.Diagnostics); ok {
		payload.DisabledRulesets = optionalnullable.From(&rulesets)
	}
	if params, ok := r.convertParamsMap(ctx, data.Params, &resp.Diagnostics); ok {
		payload.Params = params
	}

	apiResp, err := r.client.Waf.UpdatePackage(
		ctx,
		domain,
		operations.UpdateWafPackageID(pkgID),
		payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create/enable WAF package: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedDomainWafPackageDetailsBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create/enable WAF package: empty response payload.",
		)
		return
	}

	details := apiResp.HumaResponseConvertedDomainWafPackageDetailsBody.Data
	r.applyAPIPackageDetails(&data, details)
	data.DomainName = types.StringValue(domain)
	data.PackageID = types.StringValue(pkgID)
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		data.ID = types.StringValue(pkgID)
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
	var data WAFPackageResourceModel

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
	pkgID := data.PackageID.ValueString()

	apiResp, err := r.client.Waf.UpdatePackage(
		ctx,
		domain,
		operations.UpdateWafPackageID(pkgID),
		components.DomainWafPackage{},
	)
	if err != nil {
		if isWAFPackageNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF package: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedDomainWafPackageDetailsBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read WAF package: empty response payload.",
		)
		return
	}

	details := apiResp.HumaResponseConvertedDomainWafPackageDetailsBody.Data
	r.applyAPIPackageDetails(&data, details)
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		data.ID = types.StringValue(pkgID)
	}
	data.PackageID = types.StringValue(pkgID)
	data.DomainName = types.StringValue(domain)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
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

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	_, err := r.client.Waf.UpdatePackage(
		ctx,
		data.DomainName.ValueString(),
		operations.UpdateWafPackageID(data.PackageID.ValueString()),
		components.DomainWafPackage{IsEnabled: vergecloud.Pointer(false)},
	)
	if err != nil && !isWAFPackageNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete/disable WAF package: %v", err),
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

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	domain := data.DomainName.ValueString()
	pkgID := data.PackageID.ValueString()

	payload := components.DomainWafPackage{}
	if rules, ok := r.convertListString(ctx, data.DisabledRules, &resp.Diagnostics); ok {
		payload.DisabledRules = optionalnullable.From(&rules)
	}
	if rulesets, ok := r.convertListString(ctx, data.DisabledRulesets, &resp.Diagnostics); ok {
		payload.DisabledRulesets = optionalnullable.From(&rulesets)
	}
	if params, ok := r.convertParamsMap(ctx, data.Params, &resp.Diagnostics); ok {
		payload.Params = params
	}
	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		payload.IsEnabled = vergecloud.Pointer(data.IsEnabled.ValueBool())
	}

	apiResp, err := r.client.Waf.UpdatePackage(
		ctx,
		domain,
		operations.UpdateWafPackageID(pkgID),
		payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF package: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseConvertedDomainWafPackageDetailsBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update WAF package: empty response payload.",
		)
		return
	}

	details := apiResp.HumaResponseConvertedDomainWafPackageDetailsBody.Data
	r.applyAPIPackageDetails(&data, details)
	data.DomainName = types.StringValue(domain)
	data.PackageID = types.StringValue(pkgID)
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		data.ID = types.StringValue(pkgID)
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// mapWAFPackageToModel maps WAF package to model with reduced complexity.
// applyAPIPackageDetails maps SDK package details to Terraform model.
func (r *WAFPackageResource) applyAPIPackageDetails(
	model *WAFPackageResourceModel,
	api components.ConvertedDomainWafPackageDetails,
) {
	if id := api.GetID(); id != nil {
		model.ID = types.StringValue(*id)
		model.PackageID = types.StringValue(*id)
	}
	if name := api.GetName(); name != nil {
		model.Name = types.StringValue(*name)
	}
	// Vendor name (not available via getter in current SDK; leave unset)
	if enabled := api.GetIsEnabled(); enabled != nil {
		model.IsEnabled = types.BoolValue(*enabled)
	}
	// Disabled rules and rulesets are OptionalNullable in SDK; leave as null for now
	model.DisabledRules = types.ListNull(types.StringType)
	model.DisabledRulesets = types.ListNull(types.StringType)
	if params := api.GetParams(); params != nil {
		strMap := r.convertInterfaceMapToStringMap(params)
		if mp, diags := types.MapValueFrom(context.Background(), types.StringType, strMap); !diags.HasError() {
			model.Params = mp
		}
	}
	if schema := api.GetParamsSchema(); schema != nil {
		strMap := r.convertInterfaceMapToStringMap(schema)
		if mp, diags := types.MapValueFrom(context.Background(), types.StringType, strMap); !diags.HasError() {
			model.ParamsSchema = mp
		}
	}
}

// mapDisabledRules converts disabled rules to Terraform list.
// convertInterfaceMapToStringMap safely converts map[string]any to map[string]string.
func (r *WAFPackageResource) convertInterfaceMapToStringMap(
	input map[string]any,
) map[string]string {
	if input == nil {
		return nil
	}
	converted := make(map[string]string, len(input))
	for k, v := range input {
		switch vv := v.(type) {
		case string:
			converted[k] = vv
		case fmt.Stringer:
			converted[k] = vv.String()
		default:
			converted[k] = fmt.Sprintf("%v", v)
		}
	}
	return converted
}

// convertInterfaceMapToStringMap safely converts map[string]any to map[string]string.
// Helper to convert Terraform list of strings to []string
func (r *WAFPackageResource) convertListString(
	ctx context.Context,
	value types.List,
	diags *diag.Diagnostics,
) ([]string, bool) {
	var out []string
	if !value.IsNull() && !value.IsUnknown() {
		var tmp []string
		d := value.ElementsAs(ctx, &tmp, false)
		diags.Append(d...)
		if diags.HasError() {
			return nil, false
		}
		out = tmp
	}
	return out, true
}

// Helper to convert Terraform map[string]string to map[string]any for SDK
func (r *WAFPackageResource) convertParamsMap(
	ctx context.Context,
	value types.Map,
	diags *diag.Diagnostics,
) (map[string]any, bool) {
	var params map[string]string
	if !value.IsNull() && !value.IsUnknown() {
		d := value.ElementsAs(ctx, &params, false)
		diags.Append(d...)
		if diags.HasError() {
			return nil, false
		}
	}
	// Convert to map[string]any
	if params == nil {
		return nil, true
	}
	out := make(map[string]any, len(params))
	for k, v := range params {
		out[k] = v
	}
	return out, true
}

// prepareUpdateRequest converts Terraform data to API request format.
// isWAFPackageNotFound detects 404s from SDK errors for WAF package operations.
func isWAFPackageNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}
	return IsNotFoundError(err)
}
