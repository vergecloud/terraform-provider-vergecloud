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

// WAFSettingsDataSource provides access to WAF settings for a domain.
type WAFSettingsDataSource struct {
	client *vergecloud.VergeCloud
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

	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	// Pending SDK migration placeholder until vergecloud-go exposes WAF settings endpoints
	AddPendingSDKMigration(&resp.Diagnostics, "data source", "data_source_waf_settings")
	return
}
