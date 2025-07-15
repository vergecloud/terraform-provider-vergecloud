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

// WAFSettingsDataSource provides access to WAF settings for a domain.
type WAFSettingsDataSource struct {
	client *client.Client
}

// WAFSettingsDataSourceModel describes the data source data model.
type WAFSettingsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Mode       types.String `tfsdk:"mode"`
	IsEnabled  types.Bool   `tfsdk:"is_enabled"`
}

// NewWAFSettingsDataSource creates a new WAF settings data source.
func NewWAFSettingsDataSource() datasource.DataSource {
	return &WAFSettingsDataSource{}
}

// Metadata sets the data source type name.
func (d *WAFSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_settings"
}

// Schema defines the schema for the WAF settings data source.
func (d *WAFSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch WAF settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch WAF settings for.",
				Required:            true,
			},
			"mode": schema.StringAttribute{
				MarkdownDescription: "WAF mode (off, simulate, block).",
				Computed:            true,
			},
			"is_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether WAF is enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *WAFSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches WAF settings data.
func (d *WAFSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data WAFSettingsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/waf/{domain}/settings", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get WAF settings
	var apiResponse struct {
		Body models.WAFSettings `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF settings, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	settings := apiResponse.Body
	data.Mode = types.StringValue(settings.Mode)
	data.IsEnabled = types.BoolValue(settings.IsEnabled)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
