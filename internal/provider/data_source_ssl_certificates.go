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

// SSLCertificatesDataSource provides access to SSL certificates for a domain.
type SSLCertificatesDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
}

// SSLCertificatesDataSourceModel describes the data source data model.
type SSLCertificatesDataSourceModel struct {
	DomainName   types.String          `tfsdk:"domain_name"`
	Certificates []SSLCertificateModel `tfsdk:"certificates"`
}

// SSLCertificateModel describes an SSL certificate in the data source.
type SSLCertificateModel struct {
	ID          types.String `tfsdk:"id"`
	Type        types.String `tfsdk:"type"`
	Issuer      types.String `tfsdk:"issuer"`
	KeyType     types.String `tfsdk:"key_type"`
	DomainNames types.List   `tfsdk:"domain_names"`
	Active      types.Bool   `tfsdk:"active"`
	IsRevoked   types.Bool   `tfsdk:"is_revoked"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	ExpiryDate  types.String `tfsdk:"expiry_date"`
}

// NewSSLCertificatesDataSource creates a new SSL certificates data source.
func NewSSLCertificatesDataSource() datasource.DataSource {
	return &SSLCertificatesDataSource{}
}

// Metadata sets the data source type name.
func (d *SSLCertificatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ssl_certificates"
}

// Schema defines the schema for the SSL certificates data source.
func (d *SSLCertificatesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch SSL certificates for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch SSL certificates for.",
				Required:            true,
			},
			"certificates": schema.ListNestedAttribute{
				MarkdownDescription: "List of SSL certificates.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "SSL certificate identifier.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Type of SSL certificate.",
							Computed:            true,
						},
						"issuer": schema.StringAttribute{
							MarkdownDescription: "Certificate issuer.",
							Computed:            true,
						},
						"key_type": schema.StringAttribute{
							MarkdownDescription: "Key type of the certificate.",
							Computed:            true,
						},
						"domain_names": schema.ListAttribute{
							MarkdownDescription: "Domain names covered by the certificate.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"active": schema.BoolAttribute{
							MarkdownDescription: "Whether the certificate is active.",
							Computed:            true,
						},
						"is_revoked": schema.BoolAttribute{
							MarkdownDescription: "Whether the certificate is revoked.",
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Certificate creation timestamp.",
							Computed:            true,
						},
						"updated_at": schema.StringAttribute{
							MarkdownDescription: "Certificate last update timestamp.",
							Computed:            true,
						},
						"expiry_date": schema.StringAttribute{
							MarkdownDescription: "Certificate expiry date.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *SSLCertificatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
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

// Read fetches SSL certificates data.
func (d *SSLCertificatesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Read of SSL Certificates via vergecloud-go SDK is pending migration.
	// Once the SDK provides the corresponding endpoints and models, this will be implemented.
	resp.Diagnostics.AddError(
		"SSL Certificates Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
