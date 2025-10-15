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

// WAFPackagesDataSource provides access to WAF packages for a domain.
type WAFPackagesDataSource struct {
	client *vergecloud.VergeCloud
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
	vc, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud, got: %T", req.ProviderData),
		)
		return
	}
	d.client = vc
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

	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "data source", "data_source_waf_packages")
	return
}
