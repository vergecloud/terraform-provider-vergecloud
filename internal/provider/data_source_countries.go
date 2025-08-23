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

// CountriesDataSource provides access to countries list.
type CountriesDataSource struct {
	client *client.Client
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

// Read fetches countries data.
func (d *CountriesDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data CountriesDataSourceModel

	// Make API call to get countries
	var apiResponse struct {
		Data []models.Country `json:"data"`
	}

	err := d.client.Get(ctx, "/countries", &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read countries, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	countries := make([]CountryModel, len(apiResponse.Data))
	for i, country := range apiResponse.Data {
		// Convert calling codes to list
		callingCodes := make([]types.String, len(country.CallingCodes))
		for j, code := range country.CallingCodes {
			callingCodes[j] = types.StringValue(code)
		}

		callingCodesList, diags := types.ListValueFrom(ctx, types.StringType, callingCodes)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		countries[i] = CountryModel{
			Name:         types.StringValue(country.Name),
			Alpha2Code:   types.StringValue(country.Alpha2Code),
			Flag:         types.StringValue(country.Flag),
			CallingCodes: callingCodesList,
		}
	}

	data.Countries = countries

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
