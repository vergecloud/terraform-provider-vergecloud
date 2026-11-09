// Package waf implements VergeCloud WAF Terraform types.
package waf

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &wafPackageResource{}
	_ resource.ResourceWithImportState = &wafPackageResource{}
)

// WafPackageResource manages a WAF package added to a domain.
func WafPackageResource() resource.Resource {
	return &wafPackageResource{}
}

type wafPackageResource struct {
	client *client.Client
}

type wafPackageModel struct {
	ID               types.String `tfsdk:"id"`
	DomainName       types.String `tfsdk:"domain_name"`
	Name             types.String `tfsdk:"name"`
	Provider         types.String `tfsdk:"waf_provider"`
	Params           types.String `tfsdk:"params"`
	DisabledRules    types.List   `tfsdk:"disabled_rules"`
	DisabledRulesets types.List   `tfsdk:"disabled_rulesets"`
}

func (r *wafPackageResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_package"
}

func (r *wafPackageResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF package added to a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF package identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the package belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Package identifier to add to the domain (for example `new-default`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"waf_provider": tfhelper.JSONAttribute(
				"Package provider object, see the VergeCloud API reference.",
			),
			"params": tfhelper.JSONAttribute(
				"Package parameters object, see the VergeCloud API reference.",
			),
			"disabled_rules": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Rule IDs disabled on this domain package.",
			},
			"disabled_rulesets": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Ruleset IDs disabled on this domain package.",
			},
		},
	}
}

func (r *wafPackageResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *wafPackageResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data wafPackageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	applyOverrides := wafPackageHasOverrides(data)

	store := cdn.DomainWafPackageStore{}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		store.Id = data.Name.ValueString()
	}
	result, httpResp, err := r.client.SDK().WAFAPI.
		WafPackagesStore(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		DomainWafPackageStore(store).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create WAF package: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	stored := result.GetData()
	flattenWafPackage(&stored, &data)

	if applyOverrides {
		if !r.applyUpdate(ctx, &data, &resp.Diagnostics) {
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafPackageResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data wafPackageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafPackagesShow(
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
			fmt.Sprintf("Unable to read WAF package: %s", sdkErr),
		)
		return
	}

	pkg := result.GetData()
	flattenWafPackageDetails(&pkg, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafPackageResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data wafPackageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.applyUpdate(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafPackageResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data wafPackageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().WAFAPI.
		WafPackagesDestroy(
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
			fmt.Sprintf("Unable to delete WAF package: %s", sdkErr),
		)
	}
}

func (r *wafPackageResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Expected import ID in the form domain_name:package_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *wafPackageResource) applyUpdate(
	ctx context.Context,
	data *wafPackageModel,
	diagnostics *diag.Diagnostics,
) bool {
	pkg, err := expandWafPackage(*data)
	if err != nil {
		diagnostics.AddError("Invalid Configuration", err.Error())
		return false
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafPackagesUpdate(
			r.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		DomainWafPackage(pkg).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF package: %s", client.SDKError(err, httpResp)),
		)
		return false
	}

	updated := result.GetData()
	flattenWafPackageDetails(&updated, data)

	return true
}

func expandWafPackage(data wafPackageModel) (cdn.DomainWafPackage, error) {
	pkg := cdn.DomainWafPackage{
		Name:             tfhelper.StringPtr(data.Name),
		DisabledRules:    wafStringsFromList(data.DisabledRules),
		DisabledRulesets: wafStringsFromList(data.DisabledRulesets),
	}

	if !data.Provider.IsNull() && !data.Provider.IsUnknown() {
		var provider cdn.WafPackageProvider
		if err := tfhelper.UnmarshalJSON(data.Provider, &provider); err != nil {
			return pkg, err
		}

		pkg.Provider = &provider
	}

	if !data.Params.IsNull() && !data.Params.IsUnknown() {
		var params map[string]any
		if err := tfhelper.UnmarshalJSON(data.Params, &params); err != nil {
			return pkg, err
		}

		pkg.Params = params
	}

	return pkg, nil
}

func flattenWafPackage(pkg *cdn.DomainWafPackage, data *wafPackageModel) {
	if pkg == nil {
		return
	}

	data.ID = tfhelper.StringValue(pkg.Id)
	data.Name = tfhelper.StringValue(pkg.Name)
	data.Provider = tfhelper.JSONStringOrNull(pkg.Provider)
	data.Params = tfhelper.JSONStringOrNull(pkg.Params)
	data.DisabledRules = wafStringList(pkg.DisabledRules)
	data.DisabledRulesets = wafStringList(pkg.DisabledRulesets)
}

func flattenWafPackageDetails(pkg *cdn.DomainWafPackageDetails, data *wafPackageModel) {
	if pkg == nil {
		return
	}

	data.ID = tfhelper.StringValue(pkg.Id)
	data.Name = tfhelper.StringValue(pkg.Name)
	data.Provider = tfhelper.JSONStringOrNull(pkg.Provider)
	data.Params = tfhelper.JSONStringOrNull(pkg.Params)
	data.DisabledRules = wafStringList(pkg.DisabledRules)
	data.DisabledRulesets = wafStringList(pkg.DisabledRulesets)
}

func wafPackageHasOverrides(data wafPackageModel) bool {
	return (!data.Provider.IsNull() && !data.Provider.IsUnknown()) ||
		(!data.Params.IsNull() && !data.Params.IsUnknown()) ||
		(!data.DisabledRules.IsNull() && !data.DisabledRules.IsUnknown()) ||
		(!data.DisabledRulesets.IsNull() && !data.DisabledRulesets.IsUnknown())
}

func wafStringList(values []string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}

	return types.ListValueMust(types.StringType, elements)
}

func wafStringsFromList(value types.List) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	result := make([]string, 0, len(value.Elements()))
	for _, element := range value.Elements() {
		if converted, ok := element.(types.String); ok && !converted.IsNull() &&
			!converted.IsUnknown() {
			result = append(result, converted.ValueString())
		}
	}

	return result
}
