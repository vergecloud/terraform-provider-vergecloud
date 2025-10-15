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

// RateLimitSettingsDataSource provides access to rate limit settings for a domain.
type RateLimitSettingsDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
}

// RateLimitSettingsDataSourceModel describes the data source data model.
type RateLimitSettingsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	IsEnabled  types.Bool   `tfsdk:"is_enabled"`
}

// NewRateLimitSettingsDataSource creates a new rate limit settings data source.
func NewRateLimitSettingsDataSource() datasource.DataSource {
	return &RateLimitSettingsDataSource{}
}

// Metadata sets the data source type name.
func (d *RateLimitSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_settings"
}

// Schema defines the schema for the rate limit settings data source.
func (d *RateLimitSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch rate limit settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch rate limit settings for.",
				Required:            true,
			},
			"is_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether rate limiting is enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *RateLimitSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches rate limit settings data.
func (d *RateLimitSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Read of Rate Limit Settings via vergecloud-go SDK is pending migration.
	// Once the SDK provides the corresponding endpoints and models, this will be implemented.
	resp.Diagnostics.AddError(
		"Rate Limit Settings Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
