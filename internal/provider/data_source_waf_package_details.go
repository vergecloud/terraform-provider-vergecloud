// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// WAFPackageDetailsDataSource provides access to WAF package details.
type WAFPackageDetailsDataSource struct {
	client *client.Client
}

// SetClient sets the client for the data source.
func (d *WAFPackageDetailsDataSource) SetClient(client *client.Client) {
	d.client = client
}

// NewWAFPackageDetailsDataSource creates a new WAF package details data source.
func NewWAFPackageDetailsDataSource() datasource.DataSource {
	return &WAFPackageDetailsDataSource{}
}

// Metadata sets the data source type name.
func (d *WAFPackageDetailsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_package_details"
}

// Schema defines the schema for the WAF package details data source.
func (d *WAFPackageDetailsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "WAF package details data source for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"package_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "WAF package ID",
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *WAFPackageDetailsDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	ConfigureDataSource(ctx, req, resp, d)
}

// Read fetches WAF package details data.
func (d *WAFPackageDetailsDataSource) Read(
	_ context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	NotImplementedRead("WAF package details", resp)
}
