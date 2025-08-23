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

// RateLimitSettingsDataSource provides access to rate limit settings for a domain.
type RateLimitSettingsDataSource struct {
	client *client.Client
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

// Read fetches rate limit settings data.
func (d *RateLimitSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data RateLimitSettingsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/rate-limit/{domain}/settings", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get rate limit settings
	var apiResponse struct {
		Body models.RateLimitSettings `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read rate limit settings, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	settings := apiResponse.Body
	data.IsEnabled = types.BoolValue(settings.IsEnabled)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
