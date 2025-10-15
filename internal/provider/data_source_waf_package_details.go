// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// WAFPackageDetailsDataSource provides access to WAF package details.
type WAFPackageDetailsDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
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
// Note: legacy SetClient removed. Provider will pass *vergecloud.VergeCloud via Configure.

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
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud SDK client, got: %T", req.ProviderData),
		)
		return
	}
	d.client = sdk
}

// Read retrieves WAF package details.
// Pending SDK migration: This data source currently does not implement API calls using vergecloud-go SDK.
func (d *WAFPackageDetailsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Ensure client is configured
	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before running this data source.",
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "data source", "data_source_waf_package_details")
}
