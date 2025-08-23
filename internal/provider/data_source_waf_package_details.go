// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// WAFPackageDetailsDataSource provides access to WAF package details.
type WAFPackageDetailsDataSource struct {
	client *client.Client
}

// WAFPackageDetailsDataSourceModel describes the data source data model.
type WAFPackageDetailsDataSourceModel struct {
	PackageID        types.String `tfsdk:"package_id"`
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	PackageVendor    types.String `tfsdk:"package_vendor"`
	DisabledRules    types.List   `tfsdk:"disabled_rules"`
	DisabledRulesets types.List   `tfsdk:"disabled_rulesets"`
	ParamsSchema     types.Map    `tfsdk:"params_schema"`
	Rulesets         types.List   `tfsdk:"rulesets"`
}

// SetClient sets the client for the data source.
func (d *WAFPackageDetailsDataSource) SetClient(client *client.Client) {
	d.client = client
}

// NewWAFPackageDetailsDataSource creates a new WAF package details data source.
func NewWAFPackageDetailsDataSource() datasource.DataSource {
	return &WAFPackageDetailsDataSource{}
}

// Metadata sets the data source type name.
func (d *WAFPackageDetailsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_package_details"
}

// Schema defines the schema for the WAF package details data source.
func (d *WAFPackageDetailsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF package details data source for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"package_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "WAF package ID (default, comodo, or crs)",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF package identifier",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF package name",
			},
			"package_vendor": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF package provider",
			},
			"disabled_rules": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "List of disabled rules",
			},
			"disabled_rulesets": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "List of disabled rulesets",
			},
			"params_schema": schema.MapAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Parameters schema for the package",
			},
			"rulesets": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of rulesets in the package",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Ruleset ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Ruleset name",
						},
						"description": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Ruleset description",
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *WAFPackageDetailsDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	ConfigureDataSource(ctx, req, resp, d)
}

// Read fetches WAF package details data.
func (d *WAFPackageDetailsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data WAFPackageDetailsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with package ID parameter
	path := d.client.BuildPath(
		"/v1/waf/packages/{id}", map[string]string{
			"id": data.PackageID.ValueString(),
		},
	)

	// Make API call to get WAF package details
	var apiResponse struct {
		Data models.WAFPackageDetails `json:"data"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF package details, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	packageDetails := apiResponse.Data
	data.ID = types.StringValue(packageDetails.ID)
	data.Name = types.StringValue(packageDetails.Name)
	data.PackageVendor = types.StringValue(packageDetails.PackageVendor)

	// Convert disabled rules to list
	if packageDetails.DisabledRules != nil {
		disabledRules := make([]types.String, len(packageDetails.DisabledRules))
		for i, rule := range packageDetails.DisabledRules {
			disabledRules[i] = types.StringValue(rule)
		}
		disabledRulesList, diags := types.ListValueFrom(ctx, types.StringType, disabledRules)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.DisabledRules = disabledRulesList
	} else {
		data.DisabledRules = types.ListNull(types.StringType)
	}

	// Convert disabled rulesets to list
	if packageDetails.DisabledRulesets != nil {
		disabledRulesets := make([]types.String, len(packageDetails.DisabledRulesets))
		for i, ruleset := range packageDetails.DisabledRulesets {
			disabledRulesets[i] = types.StringValue(ruleset)
		}
		disabledRulesetsList, diags := types.ListValueFrom(ctx, types.StringType, disabledRulesets)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.DisabledRulesets = disabledRulesetsList
	} else {
		data.DisabledRulesets = types.ListNull(types.StringType)
	}

	// Convert params schema to map
	if packageDetails.ParamsSchema != nil {
		paramsSchemaMap, diags := types.MapValueFrom(ctx, types.StringType, packageDetails.ParamsSchema)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.ParamsSchema = paramsSchemaMap
	} else {
		data.ParamsSchema = types.MapNull(types.StringType)
	}

	// Convert rulesets to list
	if packageDetails.Rulesets != nil {
		rulesets := make([]map[string]types.String, len(packageDetails.Rulesets))
		for i, ruleset := range packageDetails.Rulesets {
			rulesets[i] = map[string]types.String{
				"id":          types.StringValue(ruleset.ID),
				"name":        types.StringValue(ruleset.Name),
				"description": types.StringValue(ruleset.Description),
			}
		}
		rulesetsObjectType := types.ObjectType{
			AttrTypes: map[string]attr.Type{
				"id":          types.StringType,
				"name":        types.StringType,
				"description": types.StringType,
			},
		}
		rulesetsList, diags := types.ListValueFrom(ctx, rulesetsObjectType, rulesets)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Rulesets = rulesetsList
	} else {
		data.Rulesets = types.ListNull(
			types.ObjectType{
				AttrTypes: map[string]attr.Type{
					"id":          types.StringType,
					"name":        types.StringType,
					"description": types.StringType,
				},
			},
		)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
