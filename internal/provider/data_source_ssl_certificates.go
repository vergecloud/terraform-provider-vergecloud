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

// SSLCertificatesDataSource provides access to SSL certificates for a domain.
type SSLCertificatesDataSource struct {
	client *client.Client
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

// Read fetches SSL certificates data.
func (d *SSLCertificatesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data SSLCertificatesDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/ssl/{domain}/certificates", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get SSL certificates
	var apiResponse struct {
		Body []models.SSLCertificate `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read SSL certificates, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	certificates := make([]SSLCertificateModel, len(apiResponse.Body))
	for i, cert := range apiResponse.Body {
		// Convert domain names to list
		domainNames := make([]types.String, len(cert.DomainNames))
		for j, domain := range cert.DomainNames {
			domainNames[j] = types.StringValue(domain)
		}

		domainNamesList, diags := types.ListValueFrom(ctx, types.StringType, domainNames)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		certificates[i] = SSLCertificateModel{
			ID:          types.StringValue(cert.ID),
			Type:        types.StringValue(cert.Type),
			Issuer:      types.StringValue(cert.Issuer),
			KeyType:     types.StringValue(cert.KeyType),
			DomainNames: domainNamesList,
			Active:      types.BoolValue(cert.Active),
			IsRevoked:   types.BoolValue(cert.IsRevoked),
		}

		// Handle timestamps
		if cert.CreatedAt.IsZero() {
			certificates[i].CreatedAt = types.StringNull()
		} else {
			certificates[i].CreatedAt = types.StringValue(cert.CreatedAt.Format("2006-01-02T15:04:05Z"))
		}

		if cert.UpdatedAt.IsZero() {
			certificates[i].UpdatedAt = types.StringNull()
		} else {
			certificates[i].UpdatedAt = types.StringValue(cert.UpdatedAt.Format("2006-01-02T15:04:05Z"))
		}

		if cert.ExpiryDate.IsZero() {
			certificates[i].ExpiryDate = types.StringNull()
		} else {
			certificates[i].ExpiryDate = types.StringValue(cert.ExpiryDate.Format("2006-01-02T15:04:05Z"))
		}
	}

	data.Certificates = certificates

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
