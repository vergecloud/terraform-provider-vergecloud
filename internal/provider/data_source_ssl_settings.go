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

// SSLSettingsDataSource provides access to SSL settings for a domain.
type SSLSettingsDataSource struct {
	client *client.Client
}

// SSLSettingsDataSourceModel describes the data source data model.
type SSLSettingsDataSourceModel struct {
	DomainName            types.String `tfsdk:"domain_name"`
	Mode                  types.String `tfsdk:"mode"`
	MinTLSVersion         types.String `tfsdk:"min_tls_version"`
	CipherSuite           types.String `tfsdk:"cipher_suite"`
	HSTSMaxAge            types.Int64  `tfsdk:"hsts_max_age"`
	HSTS                  types.Bool   `tfsdk:"hsts"`
	HSTSIncludeSubdomains types.Bool   `tfsdk:"hsts_include_subdomains"`
	HSTSPreload           types.Bool   `tfsdk:"hsts_preload"`
}

// NewSSLSettingsDataSource creates a new SSL settings data source.
func NewSSLSettingsDataSource() datasource.DataSource {
	return &SSLSettingsDataSource{}
}

// Metadata sets the data source type name.
func (d *SSLSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ssl_settings"
}

// Schema defines the schema for the SSL settings data source.
func (d *SSLSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch SSL settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch SSL settings for.",
				Required:            true,
			},
			"mode": schema.StringAttribute{
				MarkdownDescription: "SSL mode (off, flexible, full, strict).",
				Computed:            true,
			},
			"min_tls_version": schema.StringAttribute{
				MarkdownDescription: "Minimum TLS version.",
				Computed:            true,
			},
			"cipher_suite": schema.StringAttribute{
				MarkdownDescription: "Cipher suite configuration.",
				Computed:            true,
			},
			"hsts_max_age": schema.Int64Attribute{
				MarkdownDescription: "HSTS max age in seconds.",
				Computed:            true,
			},
			"hsts": schema.BoolAttribute{
				MarkdownDescription: "Whether HSTS is enabled.",
				Computed:            true,
			},
			"hsts_include_subdomains": schema.BoolAttribute{
				MarkdownDescription: "Whether HSTS includes subdomains.",
				Computed:            true,
			},
			"hsts_preload": schema.BoolAttribute{
				MarkdownDescription: "Whether HSTS preload is enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *SSLSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches SSL settings data.
func (d *SSLSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data SSLSettingsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/ssl/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get SSL settings
	var apiResponse struct {
		Body models.SSLSettings `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read SSL settings, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	settings := apiResponse.Body
	data.Mode = types.StringValue(settings.Mode)
	data.MinTLSVersion = types.StringValue(settings.MinTLSVersion)
	data.CipherSuite = types.StringValue(settings.CipherSuite)
	data.HSTSMaxAge = types.Int64Value(int64(settings.HSTSMaxAge))
	data.HSTS = types.BoolValue(settings.HSTS)
	data.HSTSIncludeSubdomains = types.BoolValue(settings.HSTSIncludeSubdomains)
	data.HSTSPreload = types.BoolValue(settings.HSTSPreload)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
