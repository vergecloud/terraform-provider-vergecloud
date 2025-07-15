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

// FeaturesDataSource provides access to features for a domain.
type FeaturesDataSource struct {
	client *client.Client
}

// FeaturesDataSourceModel describes the data source data model.
type FeaturesDataSourceModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	Features   []FeatureModel `tfsdk:"features"`
}

// FeatureModel describes a feature in the data source.
type FeatureModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

// NewFeaturesDataSource creates a new features data source.
func NewFeaturesDataSource() datasource.DataSource {
	return &FeaturesDataSource{}
}

// Metadata sets the data source type name.
func (d *FeaturesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_features"
}

// Schema defines the schema for the features data source.
func (d *FeaturesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch available features for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch features for.",
				Required:            true,
			},
			"features": schema.ListNestedAttribute{
				MarkdownDescription: "List of available features.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "Feature name.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Feature description.",
							Computed:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the feature is enabled.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *FeaturesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches features data.
func (d *FeaturesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data FeaturesDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/features/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get features
	var apiResponse struct {
		Body []models.Feature `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read features, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	features := make([]FeatureModel, len(apiResponse.Body))
	for i, feature := range apiResponse.Body {
		features[i] = FeatureModel{
			Name:        types.StringValue(feature.Name),
			Description: types.StringValue(feature.Description),
			Enabled:     types.BoolValue(feature.Enabled),
		}
	}

	data.Features = features

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
