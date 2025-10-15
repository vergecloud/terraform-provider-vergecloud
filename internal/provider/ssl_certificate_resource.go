package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &SSLCertificateResource{}
	_ resource.ResourceWithImportState = &SSLCertificateResource{}
)

// NewSSLCertificateResource creates a new SSL certificate resource.
func NewSSLCertificateResource() resource.Resource {
	return &SSLCertificateResource{}
}

// SSLCertificateResource defines the resource implementation.
type SSLCertificateResource struct {
	// SDK client root; all operations will be migrated to use this client.
	client *vergecloud.VergeCloud
}

// SSLCertificateResourceModel describes the resource data model.
type SSLCertificateResourceModel struct {
	DomainNames types.List   `tfsdk:"domain_names"`
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	Type        types.String `tfsdk:"type"`
	Issuer      types.String `tfsdk:"issuer"`
	KeyType     types.String `tfsdk:"key_type"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	ExpiryDate  types.String `tfsdk:"expiry_date"`
	Active      types.Bool   `tfsdk:"active"`
	IsRevoked   types.Bool   `tfsdk:"is_revoked"`
}

// Metadata sets the resource type name.
func (r *SSLCertificateResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ssl_certificate"
}

// Schema defines the schema for the SSL certificate resource.
func (r *SSLCertificateResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "SSL certificate resource for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "SSL certificate identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Primary domain name for the SSL certificate",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"domain_names": schema.ListAttribute{
				Required:            true,
				MarkdownDescription: "List of domain names to include in the certificate",
				ElementType:         types.StringType,
				PlanModifiers:       []planmodifier.List{
					// Custom plan modifier would go here for RequiresReplace
				},
			},
			"type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Type of SSL certificate",
			},
			"issuer": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Certificate issuer",
			},
			"key_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Key type for the certificate (rsa, ecdsa)",
			},
			"active": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the certificate is active",
			},
			"is_revoked": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the certificate is revoked",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Certificate creation timestamp",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Certificate last update timestamp",
			},
			"expiry_date": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Certificate expiry date",
			},
		},
	}
}

// Configure configures the SSL certificate resource.
func (r *SSLCertificateResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud SDK client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = sdk
}

// Create creates a SSL certificate in the API.
func (r *SSLCertificateResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	// Until the vergecloud-go SDK endpoints for SSL certificates are finalized, creation is not yet implemented.
	resp.Diagnostics.AddError(
		"SSL Certificate Create Pending SDK Migration",
		"The Create operation for SSL certificates is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// Read reads a SSL certificate from the API.
func (r *SSLCertificateResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoints for SSL certificates are finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"SSL Certificate Read Pending SDK Migration",
		"The Read operation for SSL certificates is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// Update updates a SSL certificate in the API.
func (r *SSLCertificateResource) Update(
	_ context.Context,
	_ resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// SSL certificates typically don't support updates - they require replacement
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"SSL certificate resource does not support updates. Changes require replacement.",
	)
}

// Delete deletes a SSL certificate from the API.
func (r *SSLCertificateResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Until the vergecloud-go SDK endpoints for SSL certificates are finalized, delete is not yet implemented.
	resp.Diagnostics.AddError(
		"SSL Certificate Delete Pending SDK Migration",
		"The Delete operation for SSL certificates is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, this resource will be updated to perform actual API calls via the SDK.",
	)
}

// ImportState imports a SSL certificate from the API.
func (r *SSLCertificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Mapping helpers removed: pending SDK migration, CRUD operations currently surface diagnostics.
