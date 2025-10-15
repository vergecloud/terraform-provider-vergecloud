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

// CountriesDataSource provides access to countries list.
type CountriesDataSource struct {
	// SDK client root; all operations will be migrated to use this client.
	client *vergecloud.VergeCloud
}

// CountriesDataSourceModel describes the data source data model.
type CountriesDataSourceModel struct {
	Countries []CountryModel `tfsdk:"countries"`
}

// CountryModel describes a country in the data source.
type CountryModel struct {
	Name         types.String `tfsdk:"name"`
	Alpha2Code   types.String `tfsdk:"alpha2_code"`
	Flag         types.String `tfsdk:"flag"`
	CallingCodes types.List   `tfsdk:"calling_codes"`
}

// NewCountriesDataSource creates a new countries data source.
func NewCountriesDataSource() datasource.DataSource {
	return &CountriesDataSource{}
}

// Metadata sets the data source type name.
func (d *CountriesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_countries"
}

// Schema defines the schema for the countries data source.
func (d *CountriesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch list of countries for geo-filtering.",
		Attributes: map[string]schema.Attribute{
			"countries": schema.ListNestedAttribute{
				MarkdownDescription: "List of countries.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "Country name.",
							Computed:            true,
						},
						"alpha2_code": schema.StringAttribute{
							MarkdownDescription: "ISO 3166-1 alpha-2 country code.",
							Computed:            true,
						},
						"flag": schema.StringAttribute{
							MarkdownDescription: "Country flag emoji.",
							Computed:            true,
						},
						"calling_codes": schema.ListAttribute{
							MarkdownDescription: "Country calling codes.",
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
func (d *CountriesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches countries data.
func (d *CountriesDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoints for Countries are finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Countries Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
