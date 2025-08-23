// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// WAFPackagesDataSource provides access to WAF packages for a domain.
type WAFPackagesDataSource struct {
	client *client.Client
}

// WAFPackagesDataSourceModel describes the data source data model.
type WAFPackagesDataSourceModel struct {
	DomainName types.String      `tfsdk:"domain_name"`
	Packages   []WAFPackageModel `tfsdk:"packages"`
}

// WAFPackageModel describes a WAF package in the data source.
type WAFPackageModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	PackageVendor    types.String `tfsdk:"package_vendor"`
	IsEnabled        types.Bool   `tfsdk:"is_enabled"`
	DisabledRules    types.List   `tfsdk:"disabled_rules"`
	DisabledRulesets types.List   `tfsdk:"disabled_rulesets"`
	Params           types.Map    `tfsdk:"params"`
	ParamsSchema     types.Map    `tfsdk:"params_schema"`
}

// NewWAFPackagesDataSource creates a new WAF packages data source.
func NewWAFPackagesDataSource() datasource.DataSource {
	return &WAFPackagesDataSource{}
}

// Metadata sets the data source type name.
func (d *WAFPackagesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_packages"
}

// Schema defines the schema for the WAF packages data source.
func (d *WAFPackagesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch WAF packages for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch WAF packages for.",
				Required:            true,
			},
			"packages": schema.ListNestedAttribute{
				MarkdownDescription: "List of WAF packages.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "WAF package identifier.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the WAF package.",
							Computed:            true,
						},
						"package_vendor": schema.StringAttribute{
							MarkdownDescription: "WAF package vendor.",
							Computed:            true,
						},
						"is_enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the WAF package is enabled.",
							Computed:            true,
						},
						"disabled_rules": schema.ListAttribute{
							MarkdownDescription: "List of disabled rules.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"disabled_rulesets": schema.ListAttribute{
							MarkdownDescription: "List of disabled rulesets.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"params": schema.MapAttribute{
							MarkdownDescription: "Package parameters.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"params_schema": schema.MapAttribute{
							MarkdownDescription: "Package parameters schema.",
							Computed:            true,
							ElementType:         types.StringType,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *WAFPackagesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches WAF packages data.
func (d *WAFPackagesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data WAFPackagesDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/waf/{domain}/packages", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get WAF packages
	var apiResponse struct {
		Body []models.WAFPackage `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF packages, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	packages := make([]WAFPackageModel, len(apiResponse.Body))
	for i, pkg := range apiResponse.Body {
		// Convert disabled rules to list
		var disabledRulesList types.List
		if pkg.DisabledRules != nil {
			disabledRules := make([]types.String, len(pkg.DisabledRules))
			for j, rule := range pkg.DisabledRules {
				disabledRules[j] = types.StringValue(rule)
			}
			disabledRulesListValue, diags := types.ListValueFrom(ctx, types.StringType, disabledRules)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			disabledRulesList = disabledRulesListValue
		} else {
			disabledRulesList = types.ListNull(types.StringType)
		}

		// Convert disabled rulesets to list
		var disabledRulesetsList types.List
		if pkg.DisabledRulesets != nil {
			disabledRulesets := make([]types.String, len(pkg.DisabledRulesets))
			for j, ruleset := range pkg.DisabledRulesets {
				disabledRulesets[j] = types.StringValue(ruleset)
			}
			disabledRulesetsListValue, diags := types.ListValueFrom(ctx, types.StringType, disabledRulesets)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			disabledRulesetsList = disabledRulesetsListValue
		} else {
			disabledRulesetsList = types.ListNull(types.StringType)
		}

		// Convert params to map
		var paramsMap types.Map
		if pkg.Params != nil {
			paramsMapValue, diags := types.MapValueFrom(ctx, types.StringType, pkg.Params)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			paramsMap = paramsMapValue
		} else {
			paramsMap = types.MapNull(types.StringType)
		}

		// Convert params schema to map
		var paramsSchemaMap types.Map
		if pkg.ParamsSchema != nil {
			paramsSchemaMapValue, diags := types.MapValueFrom(ctx, types.StringType, pkg.ParamsSchema)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			paramsSchemaMap = paramsSchemaMapValue
		} else {
			paramsSchemaMap = types.MapNull(types.StringType)
		}

		packages[i] = WAFPackageModel{
			ID:               types.StringValue(pkg.ID),
			Name:             types.StringValue(pkg.Name),
			PackageVendor:    types.StringValue(pkg.PackageVendor),
			IsEnabled:        types.BoolValue(pkg.IsEnabled),
			DisabledRules:    disabledRulesList,
			DisabledRulesets: disabledRulesetsList,
			Params:           paramsMap,
			ParamsSchema:     paramsSchemaMap,
		}
	}

	data.Packages = packages

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
