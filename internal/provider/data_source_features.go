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

// FeaturesDataSource provides access to features for a domain.
type FeaturesDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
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

// Read fetches features data.
func (d *FeaturesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoint for Features is finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Features Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
