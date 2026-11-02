package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &SSLCertificateResource{}
	_ resource.ResourceWithImportState = &SSLCertificateResource{}
)

// SSLCertificateResourceFactory creates a SSL certificate resource.
func SSLCertificateResourceFactory() resource.Resource {
	return &SSLCertificateResource{}
}

// SSLCertificateResource defines the resource implementation.
type SSLCertificateResource struct {
	client *client.Client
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

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

// Create creates a SSL certificate in the API.
func (r *SSLCertificateResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data SSLCertificateResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert domain names from list
	var domainNames []string
	resp.Diagnostics.Append(data.DomainNames.ElementsAs(ctx, &domainNames, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateSSLCertificateRequest{
		DomainNames: domainNames,
		KeyType:     data.KeyType.ValueString(),
	}

	// Call API
	var certificate models.SSLCertificate

	path := r.client.BuildPath(
		"/cdn/v1/ssl/{domain}/certificates", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &certificate)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create SSL certificate, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapSSLCertificateToModel(ctx, &certificate, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a SSL certificate from the API.
func (r *SSLCertificateResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data        SSLCertificateResourceModel
		certificate models.SSLCertificate
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/ssl/{domain}/certificates/{id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*SSLCertificateResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain": d.DomainName.ValueString(),
				"id":     d.ID.ValueString(),
			}
		},
		ResourceName: "SSL certificate",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			certificate, ok := apiResponse.(*models.SSLCertificate)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to SSLCertificate model",
				)
				return
			}
			model, ok := data.(*SSLCertificateResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to SSLCertificateResourceModel",
				)
				return
			}
			r.mapSSLCertificateToModel(ctx, certificate, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &certificate)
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
	var data SSLCertificateResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete SSL certificate via API
	path := r.client.BuildPath(
		"/cdn/v1/ssl/{domain}/certificates/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete SSL certificate, got error: %s", err),
		)

		return
	}
}

// ImportState imports a SSL certificate from the API.
func (r *SSLCertificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Helper function to map SSL certificate to model.
func (r *SSLCertificateResource) mapSSLCertificateToModel(
	ctx context.Context,
	certificate *models.SSLCertificate,
	data *SSLCertificateResourceModel,
	diagnostics *diag.Diagnostics,
) {
	data.ID = types.StringValue(certificate.ID)
	data.Type = types.StringValue(certificate.Type)
	data.Issuer = types.StringValue(certificate.Issuer)
	data.KeyType = types.StringValue(certificate.KeyType)
	data.Active = types.BoolValue(certificate.Active)
	data.IsRevoked = types.BoolValue(certificate.IsRevoked)

	// Convert domain names to list
	if certificate.DomainNames != nil {
		domainNames := make([]types.String, len(certificate.DomainNames))
		for i, domain := range certificate.DomainNames {
			domainNames[i] = types.StringValue(domain)
		}

		domainNamesList, diags := types.ListValueFrom(ctx, types.StringType, domainNames)
		diagnostics.Append(diags...)

		if diagnostics.HasError() {
			return
		}

		data.DomainNames = domainNamesList
	}

	// Format timestamps
	if !certificate.CreatedAt.IsZero() {
		data.CreatedAt = types.StringValue(certificate.CreatedAt.Format(time.RFC3339))
	} else {
		data.CreatedAt = types.StringNull()
	}

	if !certificate.UpdatedAt.IsZero() {
		data.UpdatedAt = types.StringValue(certificate.UpdatedAt.Format(time.RFC3339))
	} else {
		data.UpdatedAt = types.StringNull()
	}

	if !certificate.ExpiryDate.IsZero() {
		data.ExpiryDate = types.StringValue(certificate.ExpiryDate.Format(time.RFC3339))
	} else {
		data.ExpiryDate = types.StringNull()
	}
}
