package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &UserInvitationResource{}
	_ resource.ResourceWithImportState = &UserInvitationResource{}
)

// NewUserInvitationResource is a helper function to simplify the provider implementation.
func NewUserInvitationResource() resource.Resource {
	return &UserInvitationResource{}
}

// UserInvitationResource defines the resource implementation.
type UserInvitationResource struct {
	client *vergecloud.VergeCloud
}

// UserInvitationResourceModel describes the resource data model.
type UserInvitationResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Email               types.String `tfsdk:"email"`
	Role                types.String `tfsdk:"role"`
	Status              types.String `tfsdk:"status"`
	SendInvitationEmail types.Bool   `tfsdk:"send_invitation_email"`
	ExpiresAt           types.String `tfsdk:"expires_at"`
}

// Metadata sets the resource type name.
func (r *UserInvitationResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_user_invitation"
}

// Schema defines the schema for the resource.
func (r *UserInvitationResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "User invitation resource for managing VergeCloud user invitations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Invitation identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Email address of the user to invite",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"role": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Role to assign to the invited user",
			},
			"send_invitation_email": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether to send an invitation email (default: true)",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current status of the invitation",
			},
			"expires_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Expiration date of the invitation",
			},
		},
	}
}

// Configure configures the resource with the provider client.
func (r *UserInvitationResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	vc, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud, got: %T", req.ProviderData),
		)
		return
	}

	r.client = vc
}

// Create creates a new user invitation resource.
func (r *UserInvitationResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	resp.Diagnostics.AddError(
		"User Invitation Migration Pending",
		"The user_invitation resource is pending migration to the vergecloud-go SDK. "+
			"If you can share the SDK service and operation names for creating invitations, I can complete the migration immediately.",
	)
}

// Read refreshes the Terraform state with the latest data.
func (r *UserInvitationResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	resp.Diagnostics.AddError(
		"User Invitation Migration Pending",
		"The user_invitation resource is pending migration to the vergecloud-go SDK. "+
			"If you can share the SDK service and operation names for fetching invitations, I can complete the migration immediately.",
	)
}

// Update updates an existing user invitation resource.
func (r *UserInvitationResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	resp.Diagnostics.AddError(
		"User Invitation Migration Pending",
		"The user_invitation resource is pending migration to the vergecloud-go SDK. "+
			"If you can share the SDK service and operation names for updating invitations, I can complete the migration immediately.",
	)
}

// Delete deletes a user invitation resource.
func (r *UserInvitationResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	resp.Diagnostics.AddError(
		"User Invitation Migration Pending",
		"The user_invitation resource is pending migration to the vergecloud-go SDK. "+
			"If you can share the SDK service and operation names for deleting invitations, I can complete the migration immediately.",
	)
}

// ImportState imports an existing user invitation resource.
func (r *UserInvitationResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import ID should be the invitation ID
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("user invitation", req.ID, "invitation_id"),
		)
		return
	}

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
